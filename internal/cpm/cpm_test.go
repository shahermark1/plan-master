package cpm

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// 2026-01-05 是周一；以下测试全部以它为项目起点。
const startDate = "2026-01-05"

// stdCal 返回周一至周五为工作日、无节假日的日历。
func stdCal() Calendar {
	return Calendar{Workdays: [7]bool{false, true, true, true, true, true, false}}
}

type wantDates struct {
	es, ef, ls, lf string
}

type scheduleCase struct {
	name         string
	items        []Item
	deps         []Dep
	cal          Calendar
	start        string
	want         map[int64]wantDates
	wantFloat    map[int64]int
	wantFinish   string
	wantStart    string
	wantCritical []int64
}

func TestComputeSchedule(t *testing.T) {
	cases := []scheduleCase{
		{
			name: "单链 FS 推算",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 2},
				{ID: 2, Code: "B", DurationDays: 3},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: FS, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-06", ls: "2026-01-05", lf: "2026-01-06"},
				2: {es: "2026-01-07", ef: "2026-01-09", ls: "2026-01-07", lf: "2026-01-09"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-09",
			wantStart:    startDate,
			wantCritical: []int64{1, 2},
		},
		{
			name: "FS 正 lag 隔 2 个工作日",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 2},
				{ID: 2, Code: "B", DurationDays: 2},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: FS, LagDays: 2, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-06", ls: "2026-01-05", lf: "2026-01-06"},
				2: {es: "2026-01-09", ef: "2026-01-12", ls: "2026-01-09", lf: "2026-01-12"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-12",
			wantStart:    startDate,
			wantCritical: []int64{1, 2},
		},
		{
			name: "FS 负 lag 允许重叠一天",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 2},
				{ID: 2, Code: "B", DurationDays: 1},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: FS, LagDays: -1, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-06", ls: "2026-01-05", lf: "2026-01-06"},
				2: {es: "2026-01-06", ef: "2026-01-06", ls: "2026-01-06", lf: "2026-01-06"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-06",
			wantStart:    startDate,
			wantCritical: []int64{1, 2},
		},
		{
			name: "SS lag 0 同日开始",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 3},
				{ID: 2, Code: "B", DurationDays: 2},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: SS, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-07", ls: "2026-01-06", lf: "2026-01-08"},
				2: {es: "2026-01-05", ef: "2026-01-06", ls: "2026-01-06", lf: "2026-01-07"},
			},
			wantFloat:    map[int64]int{1: 1, 2: 1},
			wantFinish:   "2026-01-07",
			wantStart:    startDate,
			wantCritical: nil,
		},
		{
			name: "SS 正 lag 2 个工作日",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 3},
				{ID: 2, Code: "B", DurationDays: 2},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: SS, LagDays: 2, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-07", ls: "2026-01-05", lf: "2026-01-07"},
				2: {es: "2026-01-07", ef: "2026-01-08", ls: "2026-01-07", lf: "2026-01-08"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-08",
			wantStart:    startDate,
			wantCritical: []int64{1, 2},
		},
		{
			name: "FF lag 0 同日完成",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 3},
				{ID: 2, Code: "B", DurationDays: 2},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: FF, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-07", ls: "2026-01-05", lf: "2026-01-07"},
				2: {es: "2026-01-06", ef: "2026-01-07", ls: "2026-01-06", lf: "2026-01-07"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-07",
			wantStart:    startDate,
			wantCritical: []int64{1, 2},
		},
		{
			name: "SF lag 0 后继在前驱开始时完成",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 1, ConstraintStart: "2026-01-12"},
				{ID: 2, Code: "B", DurationDays: 3},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: SF, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-12", ef: "2026-01-12", ls: "2026-01-12", lf: "2026-01-12"},
				2: {es: "2026-01-08", ef: "2026-01-12", ls: "2026-01-08", lf: "2026-01-12"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-12",
			wantStart:    startDate,
			wantCritical: []int64{2, 1},
		},
		{
			name: "里程碑工期为 0",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 2},
				{ID: 2, Code: "M", IsMilestone: true},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: FS, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-06", ls: "2026-01-05", lf: "2026-01-06"},
				2: {es: "2026-01-07", ef: "2026-01-07", ls: "2026-01-07", lf: "2026-01-07"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-07",
			wantStart:    startDate,
			wantCritical: []int64{1, 2},
		},
		{
			name: "里程碑作为起点",
			items: []Item{
				{ID: 1, Code: "M", IsMilestone: true},
				{ID: 2, Code: "A", DurationDays: 2},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: FS, Strength: Strong}},
			cal:  stdCal(), start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-05", ls: "2026-01-05", lf: "2026-01-05"},
				2: {es: "2026-01-06", ef: "2026-01-07", ls: "2026-01-06", lf: "2026-01-07"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-07",
			wantStart:    startDate,
			wantCritical: []int64{1, 2},
		},
		{
			name: "周日单休且跳过节假日",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 3},
				{ID: 2, Code: "B", DurationDays: 1},
			},
			deps: []Dep{{Pred: 1, Succ: 2, Type: FS, Strength: Strong}},
			cal: Calendar{
				Workdays: [7]bool{false, true, true, true, true, true, true},
				Holidays: map[string]bool{"2026-01-07": true},
			},
			start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-08", ls: "2026-01-05", lf: "2026-01-08"},
				2: {es: "2026-01-09", ef: "2026-01-09", ls: "2026-01-09", lf: "2026-01-09"},
			},
			wantFloat:    map[int64]int{1: 0, 2: 0},
			wantFinish:   "2026-01-09",
			wantStart:    startDate,
			wantCritical: []int64{1, 2},
		},
		{
			name: "两条独立链的浮动时间",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 2},
				{ID: 2, Code: "B", DurationDays: 4},
			},
			cal:   stdCal(),
			start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-05", ef: "2026-01-06", ls: "2026-01-07", lf: "2026-01-08"},
				2: {es: "2026-01-05", ef: "2026-01-08", ls: "2026-01-05", lf: "2026-01-08"},
			},
			wantFloat:    map[int64]int{1: 2, 2: 0},
			wantFinish:   "2026-01-08",
			wantStart:    startDate,
			wantCritical: []int64{2},
		},
		{
			name: "约束开始日期作为下限",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 2, ConstraintStart: "2026-01-08"},
			},
			cal:   stdCal(),
			start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-08", ef: "2026-01-09", ls: "2026-01-08", lf: "2026-01-09"},
			},
			wantFloat:    map[int64]int{1: 0},
			wantFinish:   "2026-01-09",
			wantStart:    startDate,
			wantCritical: []int64{1},
		},
		{
			name: "约束落在周六则顺延到周一",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 2, ConstraintStart: "2026-01-10"},
			},
			cal:   stdCal(),
			start: startDate,
			want: map[int64]wantDates{
				1: {es: "2026-01-12", ef: "2026-01-13", ls: "2026-01-12", lf: "2026-01-13"},
			},
			wantFloat:    map[int64]int{1: 0},
			wantFinish:   "2026-01-13",
			wantStart:    startDate,
			wantCritical: []int64{1},
		},
		{
			name: "项目起点落在周六则顺延到周一",
			items: []Item{
				{ID: 1, Code: "A", DurationDays: 2},
			},
			cal:   stdCal(),
			start: "2026-01-10",
			want: map[int64]wantDates{
				1: {es: "2026-01-12", ef: "2026-01-13", ls: "2026-01-12", lf: "2026-01-13"},
			},
			wantFloat:    map[int64]int{1: 0},
			wantFinish:   "2026-01-13",
			wantStart:    "2026-01-12",
			wantCritical: []int64{1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Compute(tc.items, tc.deps, tc.cal, tc.start)
			if err != nil {
				t.Fatalf("Compute 返回错误: %v", err)
			}
			if res.ProjectStart != tc.wantStart {
				t.Errorf("ProjectStart = %q, 期望 %q", res.ProjectStart, tc.wantStart)
			}
			if res.ProjectFinish != tc.wantFinish {
				t.Errorf("ProjectFinish = %q, 期望 %q", res.ProjectFinish, tc.wantFinish)
			}
			if len(res.ProjectFinish) > 0 {
				wk := &workday{cal: tc.cal}
				for id, c := range res.Items {
					for _, s := range []string{c.ES, c.EF, c.LS, c.LF} {
						d, err := parseDate(s)
						if err != nil {
							t.Fatalf("节点 %d 输出了非法日期 %q: %v", id, s, err)
						}
						if !wk.isWorkday(d) {
							t.Errorf("节点 %d 的日期 %q 落在非工作日", id, s)
						}
					}
				}
			}
			for id, want := range tc.want {
				got, ok := res.Items[id]
				if !ok {
					t.Fatalf("结果里缺少节点 %d", id)
				}
				if got.ES != want.es {
					t.Errorf("节点 %d ES = %q, 期望 %q", id, got.ES, want.es)
				}
				if got.EF != want.ef {
					t.Errorf("节点 %d EF = %q, 期望 %q", id, got.EF, want.ef)
				}
				if got.LS != want.ls {
					t.Errorf("节点 %d LS = %q, 期望 %q", id, got.LS, want.ls)
				}
				if got.LF != want.lf {
					t.Errorf("节点 %d LF = %q, 期望 %q", id, got.LF, want.lf)
				}
			}
			for id, want := range tc.wantFloat {
				if got := res.Items[id].FloatDays; got != want {
					t.Errorf("节点 %d FloatDays = %d, 期望 %d", id, got, want)
				}
			}
			for id := range tc.want {
				wantCritical := slicesContain(tc.wantCritical, id)
				if got := res.Items[id].IsCritical; got != wantCritical {
					t.Errorf("节点 %d IsCritical = %v, 期望 %v", id, got, wantCritical)
				}
			}
			if len(res.Critical) != len(tc.wantCritical) {
				t.Fatalf("Critical = %v, 期望 %v", res.Critical, tc.wantCritical)
			}
			for i := range tc.wantCritical {
				if res.Critical[i] != tc.wantCritical[i] {
					t.Fatalf("Critical = %v, 期望 %v", res.Critical, tc.wantCritical)
				}
			}
			if len(res.Conflicts) != 0 {
				t.Errorf("不应产生 Conflict，得到 %v", res.Conflicts)
			}
			if len(res.Warnings) != 0 {
				t.Errorf("不应产生 Warnings，得到 %v", res.Warnings)
			}
		})
	}
}

func slicesContain(s []int64, v int64) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestEmptyInput(t *testing.T) {
	res, err := Compute(nil, nil, Calendar{}, "")
	if err != nil {
		t.Fatalf("空输入不应报错: %v", err)
	}
	if res.Items == nil || len(res.Items) != 0 {
		t.Fatalf("空输入应返回空 Items，得到 %#v", res.Items)
	}
	if res.ProjectStart != "" || res.ProjectFinish != "" {
		t.Fatalf("空输入日期应为空串，得到 %q / %q", res.ProjectStart, res.ProjectFinish)
	}
	if len(res.Critical) != 0 || len(res.Conflicts) != 0 || len(res.Warnings) != 0 || len(res.Cycle) != 0 {
		t.Fatalf("空输入其余字段应为空: %#v", res)
	}
}

func TestValidationErrors(t *testing.T) {
	cases := []struct {
		name  string
		items []Item
		deps  []Dep
		cal   Calendar
		start string
		want  string
	}{
		{
			name:  "重复 ID",
			items: []Item{{ID: 1, DurationDays: 1}, {ID: 1, DurationDays: 2}},
			cal:   stdCal(), start: startDate,
			want: "重复",
		},
		{
			name:  "负工期",
			items: []Item{{ID: 1, DurationDays: -3}},
			cal:   stdCal(), start: startDate,
			want: "工期不能为负数",
		},
		{
			name:  "非法 projectStart",
			items: []Item{{ID: 1, DurationDays: 1}},
			cal:   stdCal(), start: "2026-02-30",
			want: "projectStart 非法",
		},
		{
			name:  "空 projectStart",
			items: []Item{{ID: 1, DurationDays: 1}},
			cal:   stdCal(), start: "",
			want: "projectStart 非法",
		},
		{
			name:  "非法 ConstraintStart",
			items: []Item{{ID: 1, DurationDays: 1, ConstraintStart: "2026/01/08"}},
			cal:   stdCal(), start: startDate,
			want: "ConstraintStart 非法",
		},
		{
			name:  "日历没有工作日",
			items: []Item{{ID: 1, DurationDays: 1}},
			cal:   Calendar{},
			start: startDate,
			want:  "日历无效",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Compute(tc.items, tc.deps, tc.cal, tc.start)
			if err == nil {
				t.Fatalf("期望错误，实际成功: %#v", res)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误信息 %q 不包含 %q", err.Error(), tc.want)
			}
		})
	}
}

func TestCycleDetection(t *testing.T) {
	cases := []struct {
		name  string
		items []Item
		deps  []Dep
	}{
		{
			name:  "两个节点互指成环",
			items: []Item{{ID: 1, DurationDays: 1}, {ID: 2, DurationDays: 1}},
			deps: []Dep{
				{Pred: 1, Succ: 2, Type: FS, Strength: Strong},
				{Pred: 2, Succ: 1, Type: FS, Strength: Strong},
			},
		},
		{
			name:  "自环",
			items: []Item{{ID: 7, DurationDays: 1}},
			deps:  []Dep{{Pred: 7, Succ: 7, Type: FS, Strength: Strong}},
		},
		{
			name: "三节点环",
			items: []Item{
				{ID: 1, DurationDays: 1},
				{ID: 2, DurationDays: 1},
				{ID: 3, DurationDays: 1},
			},
			deps: []Dep{
				{Pred: 1, Succ: 2, Type: FS, Strength: Strong},
				{Pred: 2, Succ: 3, Type: FS, Strength: Strong},
				{Pred: 3, Succ: 1, Type: SS, Strength: Strong},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Compute(tc.items, tc.deps, stdCal(), startDate)
			if err == nil {
				t.Fatalf("有环时必须返回错误")
			}
			if !errors.Is(err, ErrCycle) {
				t.Fatalf("错误必须可用 errors.Is(err, ErrCycle) 判定，得到 %v", err)
			}
			if len(res.Cycle) < 2 {
				t.Fatalf("Cycle 应有具体环，得到 %v", res.Cycle)
			}
			if res.Cycle[0] != res.Cycle[len(res.Cycle)-1] {
				t.Fatalf("Cycle 首尾应为同一节点，得到 %v", res.Cycle)
			}
			if len(res.Items) != 0 {
				t.Fatalf("有环时不应返回半成品 Items，得到 %v", res.Items)
			}
		})
	}
}

func TestStrongDependencyConflict(t *testing.T) {
	items := []Item{
		{ID: 1, Code: "A", DurationDays: 2},
		{ID: 2, Code: "B", DurationDays: 1},
		{ID: 3, Code: "C", DurationDays: 1},
	}
	deps := []Dep{
		{Pred: 1, Succ: 3, Type: FS, Strength: Strong},
		{Pred: 2, Succ: 3, Type: FS, LagDays: 3, Strength: Strong},
	}
	res, err := Compute(items, deps, stdCal(), startDate)
	if err != nil {
		t.Fatalf("Compute 返回错误: %v", err)
	}
	// A 完成于 01-06，FS 给出 01-07；B 完成于 01-05，lag 3 给出 01-09；取最紧的 01-09。
	if got := res.Items[3].ES; got != "2026-01-09" {
		t.Fatalf("节点 C ES = %q, 期望 2026-01-09", got)
	}
	if got := res.Items[3].EF; got != "2026-01-09" {
		t.Fatalf("节点 C EF = %q, 期望 2026-01-09", got)
	}
	if len(res.Conflicts) != 1 {
		t.Fatalf("应记录 1 条 Conflict，得到 %v", res.Conflicts)
	}
	if res.Conflicts[0].Dep.Pred != 1 || res.Conflicts[0].Dep.Succ != 3 {
		t.Fatalf("Conflict 应指向被覆盖的依赖 1→3，得到 %+v", res.Conflicts[0].Dep)
	}
	if !strings.Contains(res.Conflicts[0].Msg, "2026-01-07") {
		t.Fatalf("Conflict 说明应包含被覆盖的最早开始日期，得到 %q", res.Conflicts[0].Msg)
	}
	// 两个强依赖都不满足普通 FS 的“紧接下一工作日”，但最紧约束 01-09 满足两条要求。
	if res.Items[3].ES < "2026-01-07" {
		t.Fatalf("节点 C 的开始早于依赖要求")
	}
}

func TestWeakDependencyWarnsWithoutMovingDates(t *testing.T) {
	items := []Item{
		{ID: 1, Code: "A", DurationDays: 2},
		{ID: 2, Code: "B", DurationDays: 2},
	}
	deps := []Dep{{Pred: 1, Succ: 2, Type: FS, LagDays: 2, Strength: Weak}}
	res, err := Compute(items, deps, stdCal(), startDate)
	if err != nil {
		t.Fatalf("Compute 返回错误: %v", err)
	}
	if got := res.Items[2].ES; got != "2026-01-05" {
		t.Fatalf("弱依赖不应改动日期，节点 B ES = %q 期望 2026-01-05", got)
	}
	if got := res.Items[2].EF; got != "2026-01-06" {
		t.Fatalf("弱依赖不应改动日期，节点 B EF = %q 期望 2026-01-06", got)
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("应产生 1 条 Warnings，得到 %v", res.Warnings)
	}
	msg := res.Warnings[0]
	for _, want := range []string{"弱依赖", "A", "B", "2026-01-09"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("Warning %q 缺少 %q", msg, want)
		}
	}
}

func TestWeakDependencySatisfied(t *testing.T) {
	items := []Item{
		{ID: 1, Code: "A", DurationDays: 2},
		{ID: 2, Code: "B", DurationDays: 2, ConstraintStart: "2026-01-09"},
	}
	deps := []Dep{{Pred: 1, Succ: 2, Type: FS, Strength: Weak}}
	res, err := Compute(items, deps, stdCal(), startDate)
	if err != nil {
		t.Fatalf("Compute 返回错误: %v", err)
	}
	if len(res.Warnings) != 0 {
		t.Fatalf("弱依赖已满足时不应告警，得到 %v", res.Warnings)
	}
	if got := res.Items[2].ES; got != "2026-01-09" {
		t.Fatalf("节点 B ES = %q, 期望 2026-01-09", got)
	}
}

func TestDanglingDependencyDropped(t *testing.T) {
	items := []Item{{ID: 1, Code: "A", DurationDays: 2}}
	deps := []Dep{{Pred: 99, Succ: 1, Type: FS, Strength: Strong}}
	res, err := Compute(items, deps, stdCal(), startDate)
	if err != nil {
		t.Fatalf("端点不存在的依赖应被丢弃而不是报错: %v", err)
	}
	if got := res.Items[1].ES; got != startDate {
		t.Fatalf("节点 A ES = %q, 期望 %q", got, startDate)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "已丢弃") {
		t.Fatalf("应产生丢弃告警，得到 %v", res.Warnings)
	}
}

func TestMilestoneWithDuration(t *testing.T) {
	items := []Item{{ID: 1, Code: "M", DurationDays: 4, IsMilestone: true}}
	res, err := Compute(items, nil, stdCal(), startDate)
	if err != nil {
		t.Fatalf("Compute 返回错误: %v", err)
	}
	if got := res.Items[1]; got.ES != startDate || got.EF != startDate {
		t.Fatalf("里程碑应按工期 0 处理，得到 ES=%q EF=%q", got.ES, got.EF)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "里程碑") {
		t.Fatalf("应产生里程碑工期告警，得到 %v", res.Warnings)
	}
}

func TestAddWorkdays(t *testing.T) {
	wk := &workday{cal: stdCal()}
	cases := []struct {
		from string
		n    int
		want string
	}{
		{"2026-01-05", 0, "2026-01-05"},  // 周一 +0 = 当天
		{"2026-01-05", 1, "2026-01-06"},  // 工期 2 天的最后一天
		{"2026-01-05", 2, "2026-01-07"},  // 工期 3 天的最后一天
		{"2026-01-05", 9, "2026-01-16"},  // 跨两个周末
		{"2026-01-10", 0, "2026-01-12"},  // 周六出发，落到下一个工作日
		{"2026-01-10", 1, "2026-01-13"},  // 周日出发同理，再推进 1 个工作日
		{"2026-01-12", -1, "2026-01-09"}, // 反向 1 个工作日
		{"2026-01-12", -3, "2026-01-07"},
		{"2026-01-06", -1, "2026-01-05"},
	}
	for _, tc := range cases {
		from, err := parseDate(tc.from)
		if err != nil {
			t.Fatalf("解析 %q 失败: %v", tc.from, err)
		}
		if got := fmtDate(wk.addWorkdays(from, tc.n)); got != tc.want {
			t.Errorf("addWorkdays(%s, %d) = %q, 期望 %q", tc.from, tc.n, got, tc.want)
		}
	}
	if wk.err != nil {
		t.Fatalf("合法日历不应产生错误: %v", wk.err)
	}
}

func TestDatesAlwaysWorkdays(t *testing.T) {
	cal := Calendar{
		Workdays: [7]bool{false, true, true, true, true, true, false},
		Holidays: map[string]bool{
			"2026-01-06": true,
			"2026-01-13": true,
			"2026-01-20": true,
		},
	}
	items := []Item{
		{ID: 1, Code: "A", DurationDays: 5},
		{ID: 2, Code: "B", DurationDays: 3},
		{ID: 3, Code: "C", DurationDays: 2},
		{ID: 4, Code: "M", IsMilestone: true},
	}
	deps := []Dep{
		{Pred: 1, Succ: 2, Type: FS, Strength: Strong},
		{Pred: 2, Succ: 3, Type: SS, LagDays: 1, Strength: Strong},
		{Pred: 3, Succ: 4, Type: FF, Strength: Strong},
	}
	res, err := Compute(items, deps, cal, "2026-01-03")
	if err != nil {
		t.Fatalf("Compute 返回错误: %v", err)
	}
	wk := &workday{cal: cal}
	for id, c := range res.Items {
		for _, s := range []string{c.ES, c.EF, c.LS, c.LF} {
			d, err := parseDate(s)
			if err != nil {
				t.Fatalf("节点 %d 日期 %q 非法: %v", id, s, err)
			}
			if !wk.isWorkday(d) {
				t.Fatalf("节点 %d 日期 %q 落在非工作日", id, s)
			}
			if c.ES > c.EF {
				t.Fatalf("节点 %d ES %q 晚于 EF %q", id, c.ES, c.EF)
			}
			if c.LS > c.LF {
				t.Fatalf("节点 %d LS %q 晚于 LF %q", id, c.LS, c.LF)
			}
		}
	}
	if _, err := time.Parse(dateLayout, res.ProjectFinish); err != nil {
		t.Fatalf("ProjectFinish %q 非法: %v", res.ProjectFinish, err)
	}
}

func TestDeterministicOutput(t *testing.T) {
	items := []Item{
		{ID: 3, Code: "C", DurationDays: 2},
		{ID: 1, Code: "A", DurationDays: 2},
		{ID: 2, Code: "B", DurationDays: 3},
	}
	deps := []Dep{
		{Pred: 1, Succ: 2, Type: FS, Strength: Strong},
		{Pred: 2, Succ: 3, Type: FS, Strength: Strong},
		{Pred: 3, Succ: 1, Type: FF, Strength: Weak},
	}
	first, err := Compute(items, deps, stdCal(), startDate)
	if err != nil {
		t.Fatalf("Compute 返回错误: %v", err)
	}
	second, err := Compute(items, deps, stdCal(), startDate)
	if err != nil {
		t.Fatalf("Compute 返回错误: %v", err)
	}
	if first.ProjectFinish != second.ProjectFinish || len(first.Critical) != len(second.Critical) {
		t.Fatalf("同样的输入应得到同样的结果")
	}
	for i := range first.Critical {
		if first.Critical[i] != second.Critical[i] {
			t.Fatalf("Critical 应稳定有序: %v vs %v", first.Critical, second.Critical)
		}
	}
	for id, a := range first.Items {
		if a != second.Items[id] {
			t.Fatalf("节点 %d 两次结果不同: %+v vs %+v", id, a, second.Items[id])
		}
	}
}
