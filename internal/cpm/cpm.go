// Package cpm 实现关键路径（CPM）推算：把任务工期、依赖关系与工作日历推算成日历日期。
//
// 日期一律使用 "2006-01-02" 字符串，内部用 UTC 零点的 time.Time 计算，不做时区换算。
//
// 工作日语义：
//   - 工作日由 Calendar.Workdays（0=周日 ... 6=周六）与 Calendar.Holidays 共同决定：
//     Workdays 标记为 true 且不在 Holidays 里的日期才是工作日。
//   - addWorkdays(from, n)：把 from 起的第一个工作日算作第 1 个工作日，再向后推进
//     n 个工作日并返回该日期。因此 addWorkdays(from, 0) 就是「从 from 起的第一个
//     工作日」（里程碑用），addWorkdays(from, 工期-1) 就是工期对应的最后一个工作日
//     （EF）。n<0 时向过去同样推进 |n| 个工作日。
//   - 依赖滞后 LagDays 以工作日计：FS 的 lag=0 表示紧接前驱完成后的下一个工作日
//     开始，lag>0 表示中间再隔 lag 个工作日，lag<0 表示提前 |lag| 个工作日；
//     SS/FF/SF 的 lag=0 表示同一天（同日开始 / 同日完成）。
//
// 强依赖（strong）参与正反向推算；弱依赖（weak）不参与推算，只在结果上做一致性
// 检查，不满足时写入 Result.Warnings。
package cpm

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

const dateLayout = "2006-01-02"

// maxScanDays 限制单次工作日搜索的跨度，避免病态日历（例如整年都标记成节假日）
// 导致死循环；正常日程远小于该跨度。
const maxScanDays = 36600

// ErrCycle 表示依赖图中存在环。Compute 返回的错误可用
// errors.Is(err, ErrCycle) 判定。
var ErrCycle = errors.New("cycle detected")

// DepType 是依赖类型。
type DepType string

const (
	// FS 完成-开始：后继不能早于前驱完成后（隔 lag 个工作日）开始。
	FS DepType = "FS"
	// SS 开始-开始：后继不能早于前驱开始后（隔 lag 个工作日）开始。
	SS DepType = "SS"
	// FF 完成-完成：后继不能早于前驱完成后（隔 lag 个工作日）完成。
	FF DepType = "FF"
	// SF 开始-完成：后继不能早于前驱开始后（隔 lag 个工作日）完成。
	SF DepType = "SF"
)

// Strength 是依赖强度。空值按 Strong 处理。
type Strength string

const (
	Strong Strength = "strong"
	Weak   Strength = "weak"
)

// Item 是一个任务节点。DurationDays 按工作日计；里程碑工期为 0。
type Item struct {
	ID              int64
	Code            string
	Name            string
	DurationDays    int
	IsMilestone     bool
	ConstraintStart string // 可选，"2006-01-02"；作为开始日期下限
}

// Dep 是一条依赖边。
type Dep struct {
	Pred     int64
	Succ     int64
	Type     DepType
	LagDays  int // 工作日，可为负
	Strength Strength
}

// Calendar 是工作日历。
type Calendar struct {
	Workdays [7]bool         // 0=周日 ... 6=周六
	Holidays map[string]bool // "2006-01-02" -> true 表示非工作日
}

// Computed 是单个节点的推算结果，日期均为 "2006-01-02"。
type Computed struct {
	ES         string
	EF         string
	LS         string
	LF         string
	FloatDays  int
	IsCritical bool
}

// Conflict 记录「节点实际开始时间高于某条强依赖给出的最早时间」的情形。
type Conflict struct {
	Dep Dep
	Msg string
}

// Result 是推算结果。
type Result struct {
	Items         map[int64]Computed
	ProjectStart  string
	ProjectFinish string
	Critical      []int64 // 关键路径节点 ID，按 ES 升序（同 ES 按 ID 升序）
	Conflicts     []Conflict
	Warnings      []string
	Cycle         []int64 // 拓扑排序失败时的环（有序、首尾为同一节点），无环时为空
}

// Compute 把依赖关系与工期推算成日历日期。
// projectStart 是推算起点；若某节点有 ConstraintStart 晚于推算的 ES，则取约束值。
func Compute(items []Item, deps []Dep, cal Calendar, projectStart string) (Result, error) {
	if len(items) == 0 {
		return Result{Items: map[int64]Computed{}}, nil
	}

	startDate, err := parseDate(projectStart)
	if err != nil {
		return Result{}, fmt.Errorf("projectStart 非法: %w", err)
	}
	if !cal.hasWorkday() {
		return Result{}, errors.New("日历无效：Workdays 未标记任何工作日")
	}

	wk := &workday{cal: cal}
	start := wk.addWorkdays(startDate, 0)
	if wk.err != nil {
		return Result{}, wk.err
	}

	byID := make(map[int64]Item, len(items))
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		if _, dup := byID[it.ID]; dup {
			return Result{}, fmt.Errorf("节点 ID 重复: %d", it.ID)
		}
		if it.DurationDays < 0 {
			return Result{}, fmt.Errorf("节点 %s 的工期不能为负数: %d", labelOf(it), it.DurationDays)
		}
		byID[it.ID] = it
		ids = append(ids, it.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	warnings := make([]string, 0)
	dur := make(map[int64]int, len(ids))
	for _, id := range ids {
		it := byID[id]
		d := it.DurationDays
		if it.IsMilestone && d > 0 {
			warnings = append(warnings, fmt.Sprintf("节点 %s 是里程碑但工期为 %d，已按 0 处理", labelOf(it), d))
			d = 0
		}
		dur[id] = d
	}

	constraint := make(map[int64]time.Time, len(ids))
	for _, id := range ids {
		raw := byID[id].ConstraintStart
		if raw == "" {
			continue
		}
		t, err := parseDate(raw)
		if err != nil {
			return Result{}, fmt.Errorf("节点 %s 的 ConstraintStart 非法: %w", labelOf(byID[id]), err)
		}
		c := wk.addWorkdays(t, 0)
		if wk.err != nil {
			return Result{}, wk.err
		}
		constraint[id] = c
	}

	// 依赖清洗：排序保证后续处理与报错顺序确定；端点不存在时丢弃并告警。
	sortedDeps := make([]Dep, len(deps))
	copy(sortedDeps, deps)
	sort.Slice(sortedDeps, func(i, j int) bool { return depLess(sortedDeps[i], sortedDeps[j]) })

	valid := make([]Dep, 0, len(sortedDeps))
	for _, dep := range sortedDeps {
		if _, ok := byID[dep.Pred]; !ok {
			warnings = append(warnings, fmt.Sprintf("依赖 %d→%d 的前驱节点不存在，已丢弃", dep.Pred, dep.Succ))
			continue
		}
		if _, ok := byID[dep.Succ]; !ok {
			warnings = append(warnings, fmt.Sprintf("依赖 %d→%d 的后继节点不存在，已丢弃", dep.Pred, dep.Succ))
			continue
		}
		switch dep.Type {
		case FS, SS, FF, SF:
		case "":
			dep.Type = FS
		default:
			warnings = append(warnings, fmt.Sprintf("依赖 %d→%d 的类型 %q 未知，已按 FS 处理", dep.Pred, dep.Succ, string(dep.Type)))
			dep.Type = FS
		}
		valid = append(valid, dep)
	}

	// 只有强依赖参与推算；弱依赖不约束日期，因此拓扑排序也只按强依赖建图，
	// 避免纯弱依赖造成的环让整个推算失败（这类环会在下面以 Warnings 提示）。
	strongDeps := make([]Dep, 0, len(valid))
	preds := make(map[int64][]Dep, len(ids))
	succs := make(map[int64][]Dep, len(ids))
	for _, dep := range valid {
		if !isStrong(dep.Strength) {
			continue
		}
		strongDeps = append(strongDeps, dep)
		preds[dep.Succ] = append(preds[dep.Succ], dep)
		succs[dep.Pred] = append(succs[dep.Pred], dep)
	}

	order, cycle := topoOrder(ids, strongDeps)
	if cycle != nil {
		return Result{Items: map[int64]Computed{}, Cycle: cycle},
			fmt.Errorf("%w: 检测到循环依赖，环为 %v", ErrCycle, cycle)
	}
	if len(strongDeps) != len(valid) {
		if _, weakCycle := topoOrder(ids, valid); weakCycle != nil {
			warnings = append(warnings, fmt.Sprintf("弱依赖之间存在环，已忽略（环为 %v）", weakCycle))
		}
	}

	es := make(map[int64]time.Time, len(ids))
	ef := make(map[int64]time.Time, len(ids))
	conflicts := make([]Conflict, 0)

	for _, id := range order {
		succDur := dur[id]
		earliest := start

		strong := preds[id]
		reqs := make([]time.Time, len(strong))
		for i, dep := range strong {
			req := impliedES(dep, es[dep.Pred], ef[dep.Pred], succDur, wk)
			reqs[i] = req
			if req.After(earliest) {
				earliest = req
			}
		}
		if c, ok := constraint[id]; ok && c.After(earliest) {
			earliest = c
		}
		if len(strong) > 1 {
			for i, dep := range strong {
				if reqs[i].Before(earliest) {
					conflicts = append(conflicts, Conflict{
						Dep: dep,
						Msg: fmt.Sprintf("节点 %s 同时受多个强依赖约束：%s 要求的最早开始为 %s，最终采用更紧的 %s",
							labelOf(byID[id]), depText(byID, dep), fmtDate(reqs[i]), fmtDate(earliest)),
					})
				}
			}
		}
		es[id] = earliest
		if succDur == 0 {
			ef[id] = earliest
		} else {
			ef[id] = wk.addWorkdays(earliest, succDur-1)
		}
		if wk.err != nil {
			return Result{}, wk.err
		}
	}

	projectFinish := ef[order[0]]
	for _, id := range order {
		if ef[id].After(projectFinish) {
			projectFinish = ef[id]
		}
	}

	lf := make(map[int64]time.Time, len(ids))
	ls := make(map[int64]time.Time, len(ids))
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		succDur := dur[id]

		var latest time.Time
		hasConstraint := false
		for _, dep := range succs[id] {
			var candidate time.Time
			switch dep.Type {
			case FS:
				// succ.ES >= pred.EF + lag + 1 个工作日
				candidate = wk.addWorkdays(ls[dep.Succ], -(dep.LagDays + 1))
			case SS:
				// succ.ES >= pred.ES + lag，约束的是 pred 的开始
				candidate = startToFinish(wk.addWorkdays(ls[dep.Succ], -dep.LagDays), succDur, wk)
			case FF:
				// succ.EF >= pred.EF + lag
				candidate = wk.addWorkdays(lf[dep.Succ], -dep.LagDays)
			case SF:
				// succ.EF >= pred.ES + lag，约束的是 pred 的开始
				candidate = startToFinish(wk.addWorkdays(lf[dep.Succ], -dep.LagDays), succDur, wk)
			}
			if wk.err != nil {
				return Result{}, wk.err
			}
			if !hasConstraint || candidate.Before(latest) {
				latest = candidate
				hasConstraint = true
			}
		}
		if !hasConstraint {
			lf[id] = projectFinish
		} else {
			lf[id] = latest
		}
		ls[id] = finishToStart(lf[id], succDur, wk)
		if wk.err != nil {
			return Result{}, wk.err
		}
	}

	itemsOut := make(map[int64]Computed, len(ids))
	critical := make([]int64, 0)
	for _, id := range ids {
		float := wk.between(es[id], ls[id])
		c := Computed{
			ES:         fmtDate(es[id]),
			EF:         fmtDate(ef[id]),
			LS:         fmtDate(ls[id]),
			LF:         fmtDate(lf[id]),
			FloatDays:  float,
			IsCritical: float <= 0,
		}
		itemsOut[id] = c
		if c.IsCritical {
			critical = append(critical, id)
		}
	}
	if wk.err != nil {
		return Result{}, wk.err
	}
	sort.SliceStable(critical, func(i, j int) bool {
		ei, ej := es[critical[i]], es[critical[j]]
		if !ei.Equal(ej) {
			return ei.Before(ej)
		}
		return critical[i] < critical[j]
	})

	// 弱依赖只做一致性检查，不改变日期。
	for _, dep := range valid {
		if isStrong(dep.Strength) {
			continue
		}
		var actual, required time.Time
		kind := "开始"
		switch dep.Type {
		case FS:
			required = wk.addWorkdays(ef[dep.Pred], dep.LagDays+1)
			actual = es[dep.Succ]
		case SS:
			required = wk.addWorkdays(es[dep.Pred], dep.LagDays)
			actual = es[dep.Succ]
		case FF:
			required = wk.addWorkdays(ef[dep.Pred], dep.LagDays)
			actual = ef[dep.Succ]
			kind = "完成"
		case SF:
			required = wk.addWorkdays(es[dep.Pred], dep.LagDays)
			actual = ef[dep.Succ]
			kind = "完成"
		}
		if wk.err != nil {
			return Result{}, wk.err
		}
		if actual.Before(required) {
			warnings = append(warnings, fmt.Sprintf("弱依赖 %s→%s 不满足：%s 计划%s %s 早于要求的最早%s %s",
				labelOf(byID[dep.Pred]), labelOf(byID[dep.Succ]), labelOf(byID[dep.Succ]), kind, fmtDate(actual), kind, fmtDate(required)))
		}
	}

	return Result{
		Items:         itemsOut,
		ProjectStart:  fmtDate(start),
		ProjectFinish: fmtDate(projectFinish),
		Critical:      critical,
		Conflicts:     conflicts,
		Warnings:      warnings,
	}, nil
}

// impliedES 返回某条强依赖对后继最早开始时间的要求。
func impliedES(dep Dep, predES, predEF time.Time, succDur int, wk *workday) time.Time {
	switch dep.Type {
	case SS:
		return wk.addWorkdays(predES, dep.LagDays)
	case FF:
		return finishToStart(wk.addWorkdays(predEF, dep.LagDays), succDur, wk)
	case SF:
		return finishToStart(wk.addWorkdays(predES, dep.LagDays), succDur, wk)
	default: // FS
		return wk.addWorkdays(predEF, dep.LagDays+1)
	}
}

// startToFinish 由开始日期与工期得到最后一个工作日；工期为 0 时即开始日期。
func startToFinish(ls time.Time, duration int, wk *workday) time.Time {
	if duration == 0 {
		return ls
	}
	return wk.addWorkdays(ls, duration-1)
}

// finishToStart 由最后一个工作日与工期反推开始日期；工期为 0 时即该日期。
func finishToStart(lf time.Time, duration int, wk *workday) time.Time {
	if duration == 0 {
		return lf
	}
	return wk.addWorkdays(lf, -(duration - 1))
}

// topoOrder 按 ID 升序做 Kahn 拓扑排序；失败时返回剩余子图里的一条具体环。
func topoOrder(ids []int64, deps []Dep) ([]int64, []int64) {
	indeg := make(map[int64]int, len(ids))
	succs := make(map[int64][]Dep, len(ids))
	for _, dep := range deps {
		succs[dep.Pred] = append(succs[dep.Pred], dep)
		indeg[dep.Succ]++
	}

	ready := make([]int64, 0, len(ids))
	for _, id := range ids {
		if indeg[id] == 0 {
			ready = append(ready, id)
		}
	}

	order := make([]int64, 0, len(ids))
	for len(ready) > 0 {
		sort.Slice(ready, func(i, j int) bool { return ready[i] < ready[j] })
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		for _, dep := range succs[id] {
			indeg[dep.Succ]--
			if indeg[dep.Succ] == 0 {
				ready = append(ready, dep.Succ)
			}
		}
	}

	if len(order) == len(ids) {
		return order, nil
	}
	return order, findCycle(ids, succs)
}

// findCycle 在 Kahn 之后的剩余子图里用深度优先搜索找出一条具体环。
// 返回 [a, b, ..., a]，首尾为同一节点。
func findCycle(ids []int64, succs map[int64][]Dep) []int64 {
	color := make(map[int64]int, len(ids))
	pos := make(map[int64]int, len(ids))
	stack := make([]int64, 0, len(ids))
	var cycle []int64

	var dfs func(int64) bool
	dfs = func(id int64) bool {
		color[id] = 1
		pos[id] = len(stack)
		stack = append(stack, id)
		for _, dep := range succs[id] {
			switch color[dep.Succ] {
			case 0:
				if dfs(dep.Succ) {
					return true
				}
			case 1:
				cycle = append(cycle, stack[pos[dep.Succ]:]...)
				cycle = append(cycle, dep.Succ)
				return true
			}
		}
		stack = stack[:len(stack)-1]
		delete(pos, id)
		color[id] = 2
		return false
	}

	for _, id := range ids {
		if color[id] == 0 && dfs(id) {
			break
		}
	}
	return cycle
}

// workday 承载日历运算；一旦搜索超出 maxScanDays 就把错误记在 err 上。
type workday struct {
	cal Calendar
	err error
}

func (w *workday) isWorkday(d time.Time) bool {
	if !w.cal.Workdays[d.Weekday()] {
		return false
	}
	if w.cal.Holidays == nil {
		return true
	}
	return !w.cal.Holidays[d.Format(dateLayout)]
}

func (w *workday) onOrAfter(d time.Time) time.Time {
	if w.err != nil {
		return d
	}
	for i := 0; i < maxScanDays; i++ {
		if w.isWorkday(d) {
			return d
		}
		d = d.AddDate(0, 0, 1)
	}
	return w.fail(d)
}

func (w *workday) onOrBefore(d time.Time) time.Time {
	if w.err != nil {
		return d
	}
	for i := 0; i < maxScanDays; i++ {
		if w.isWorkday(d) {
			return d
		}
		d = d.AddDate(0, 0, -1)
	}
	return w.fail(d)
}

func (w *workday) fail(d time.Time) time.Time {
	if w.err == nil {
		w.err = errors.New("日历中找不到可用工作日，请检查 Workdays 与 Holidays")
	}
	return d
}

// addWorkdays 把 from 起的第一个工作日算作第 1 个工作日，再向后（n>0）或向过去
// （n<0）推进 |n| 个工作日。n=0 返回 from 起的第一个工作日（里程碑语义）。
func (w *workday) addWorkdays(from time.Time, n int) time.Time {
	var cur time.Time
	step := 1
	if n >= 0 {
		cur = w.onOrAfter(from)
	} else {
		cur = w.onOrBefore(from)
		step = -1
		n = -n
	}
	if w.err != nil {
		return cur
	}
	for i := 0; i < n; i++ {
		next := cur.AddDate(0, 0, step)
		if step > 0 {
			cur = w.onOrAfter(next)
		} else {
			cur = w.onOrBefore(next)
		}
		if w.err != nil {
			return cur
		}
	}
	return cur
}

// between 返回 (a, b] 区间内的工作日数量；b 早于 a 时返回负数。
func (w *workday) between(a, b time.Time) int {
	if w.err != nil {
		return 0
	}
	if b.Before(a) {
		return -w.between(b, a)
	}
	count := 0
	cur := a
	for i := 0; i < maxScanDays; i++ {
		cur = cur.AddDate(0, 0, 1)
		if cur.After(b) {
			return count
		}
		if w.isWorkday(cur) {
			count++
		}
	}
	return count
}

func (c Calendar) hasWorkday() bool {
	for _, ok := range c.Workdays {
		if ok {
			return true
		}
	}
	return false
}

func isStrong(s Strength) bool { return s != Weak }

func parseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, errors.New("日期为空")
	}
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("日期 %q 不是 2006-01-02 格式", s)
	}
	return t, nil
}

func fmtDate(t time.Time) string { return t.Format(dateLayout) }

func labelOf(it Item) string {
	if it.Code != "" {
		return it.Code
	}
	if it.Name != "" {
		return it.Name
	}
	return fmt.Sprintf("#%d", it.ID)
}

func depText(byID map[int64]Item, dep Dep) string {
	return fmt.Sprintf("%s→%s (%s, lag %d)", labelOf(byID[dep.Pred]), labelOf(byID[dep.Succ]), dep.Type, dep.LagDays)
}

func depLess(a, b Dep) bool {
	if a.Pred != b.Pred {
		return a.Pred < b.Pred
	}
	if a.Succ != b.Succ {
		return a.Succ < b.Succ
	}
	if a.Type != b.Type {
		return a.Type < b.Type
	}
	if a.LagDays != b.LagDays {
		return a.LagDays < b.LagDays
	}
	return a.Strength < b.Strength
}
