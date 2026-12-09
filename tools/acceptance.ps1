# 计划管理系统接口验收脚本（PowerShell 7+）
# 用法：  .\tools\acceptance.ps1 -BaseUrl http://127.0.0.1:8080 -User admin -Password Admin@123
# 说明：  需要服务已启动；脚本会创建一条名为「验收测试计划」的计划并走完 提交→审批→基线→对比→导出导入→看板 流程。
param(
    [string]$BaseUrl = "http://127.0.0.1:8080",
    [string]$User = "admin",
    [string]$Password = "Admin@123"
)

$ErrorActionPreference = "Stop"
$base = "$BaseUrl/api"
$script:tk = ""
$script:pass = 0
$script:fail = 0

function J($o) { $o | ConvertTo-Json -Depth 8 -Compress }
function Check($name, $cond, $detail = "") {
    if ($cond) { $script:pass++; Write-Host ("  [PASS] " + $name + " " + $detail) -ForegroundColor Green }
    else { $script:fail++; Write-Host ("  [FAIL] " + $name + " " + $detail) -ForegroundColor Red }
}
function Call($method, $path, $body) {
    $h = @{ Authorization = "Bearer $script:tk" }
    if ($null -ne $body) {
        return Invoke-RestMethod -Method $method -Uri "$base$path" -Headers $h -ContentType "application/json; charset=utf-8" -Body ([Text.Encoding]::UTF8.GetBytes((J $body)))
    }
    return Invoke-RestMethod -Method $method -Uri "$base$path" -Headers $h
}
function CallRaw($path) {
    $h = @{ Authorization = "Bearer $script:tk" }
    return Invoke-WebRequest -Method Get -Uri "$base$path" -Headers $h
}

Write-Host "== 1. 认证 ==" -ForegroundColor Cyan
$health = Invoke-RestMethod -Method Get -Uri "$base/health"
Check "健康检查" ($health.data.status -eq "ok")
$login = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType "application/json" -Body ([Text.Encoding]::UTF8.GetBytes((J @{ username = $User; password = $Password })))
$script:tk = $login.data.token
Check "管理员登录" ($null -ne $script:tk)
$me = Call GET "/auth/me"
Check "获取当前用户" ($me.data.user.username -eq $User)

Write-Host "== 2. 基础数据 ==" -ForegroundColor Cyan
$projects = (Call GET "/projects").data
$stds = (Call GET "/std").data
$cals = (Call GET "/calendars").data
$orgs = (Call GET "/orgs").data
Check "项目列表" ($projects.Count -gt 0) ("count=" + $projects.Count)
Check "标准工期列表" ($stds.Count -gt 0) ("count=" + $stds.Count)
Check "组织架构" ($orgs.Count -gt 0) ("count=" + $orgs.Count)
Check "工作日历" ($cals.Count -gt 0) ("workdays=" + $cals[0].workdays)

Write-Host "== 3. 标准工期 ==" -ForegroundColor Cyan
$stdVid = $stds[0].current_version_id
$stdDetail = Call GET ("/std/versions/" + $stdVid)
Check "标准版本节点" ($stdDetail.data.nodes.Count -gt 0) ("nodes=" + $stdDetail.data.nodes.Count)
Check "标准版本依赖" ($stdDetail.data.deps.Count -gt 0) ("deps=" + $stdDetail.data.deps.Count)
$stdFile = Join-Path $env:TEMP "acc_std.xlsx"
Invoke-WebRequest -Uri "$base/std/versions/$stdVid/export" -Headers @{ Authorization = "Bearer $script:tk" } -OutFile $stdFile | Out-Null
Check "标准导出 Excel" ((Get-Item $stdFile).Length -gt 2000) ("bytes=" + (Get-Item $stdFile).Length)

Write-Host "== 4. 项目计划 ==" -ForegroundColor Cyan
# 每个项目只允许一个总控计划，因此验收时新建一个专用项目
$cityOrg = $orgs | Where-Object { $_.level -eq 3 } | Select-Object -First 1
$projCode = "ACC-" + (Get-Date -Format "MMddHHmmss")
$proj = (Call POST "/projects" @{
    name = "验收测试项目"; code = $projCode; org_id = $cityOrg.id; business_type = "住宅"
    planned_start = (Get-Date).ToString("yyyy-MM-dd"); planned_end = (Get-Date).AddYears(2).ToString("yyyy-MM-dd")
    address = "验收"; note = "acceptance.ps1 自动创建"; status = "在建"
}).data
Check "新建项目" ($proj.id -gt 0) ("project_id=" + $proj.id)
$newPlan = Call POST "/plans" @{ project_id = $proj.id; std_version_id = $stdVid; calendar_id = $cals[0].id; name = "验收测试计划" }
$planId = $newPlan.data.id
Check "创建计划" ($planId -gt 0) ("plan_id=" + $planId + " project=" + $proj.name)
$detail = Call GET ("/plans/" + $planId)
$planVid = $detail.data.version.id
Check "计划节点生成" ($detail.data.items.Count -gt 0) ("items=" + $detail.data.items.Count + " deps=" + $detail.data.deps.Count)
Check "CPM 推算" ($null -ne $detail.data.items[0].es) ("es=" + $detail.data.items[0].es + " ef=" + $detail.data.items[0].ef + " critical=" + $detail.data.items[0].critical)

$items = $detail.data.items
$saveItems = @()
foreach ($i in $items) { $saveItems += [ordered]@{ code = $i.code; name = $i.name; category = ""; org_id = 0; pred_codes = $null; duration_days = $i.duration_days; is_milestone = $i.is_milestone; start_date = $i.start_date; finish_date = $i.finish_date; actual_start = $i.actual_start; actual_finish = $i.actual_finish; progress = $i.actual_progress; weight = 1; responsible = "" } }
$saveDeps = @()
foreach ($d in $detail.data.deps) { $saveDeps += [ordered]@{ pred_code = $d.pred_code; succ_code = $d.succ_code; dep_type = $d.dep_type; lag_days = $d.lag_days; strength = $d.strength } }
$saved = Call PUT ("/plans/$planId/versions/$planVid/content") @{ items = $saveItems; deps = $saveDeps }
Check "保存计划内容" ($saved.data.items.Count -eq $items.Count) ("items=" + $saved.data.items.Count)

$target = $items | Where-Object { -not $_.is_milestone } | Select-Object -First 1
Call PUT ("/plans/$planId/versions/$planVid/items/" + $target.code) @{ actual_start = "2026-11-02"; actual_finish = ""; progress = 30 } | Out-Null
$after = Call GET ("/plans/" + $planId)
$t2 = $after.data.items | Where-Object { $_.code -eq $target.code }
Check "实际填报" ($t2.actual_progress -eq 30) ("progress=" + $t2.actual_progress + " light=" + $t2.light)

$planFile = Join-Path $env:TEMP "acc_plan.xlsx"
Invoke-WebRequest -Uri "$base/plans/$planId/versions/$planVid/export" -Headers @{ Authorization = "Bearer $script:tk" } -OutFile $planFile | Out-Null
Check "计划导出 Excel" ((Get-Item $planFile).Length -gt 2000) ("bytes=" + (Get-Item $planFile).Length)
$imp = Invoke-RestMethod -Method Post -Uri "$base/plans/$planId/versions/$planVid/import" -Headers @{ Authorization = "Bearer $script:tk" } -Form @{ file = Get-Item $planFile }
Check "计划导入往返" ($imp.data.count -eq 0) ("rows=" + $imp.data.count)

Write-Host "== 5. 版本与审批 ==" -ForegroundColor Cyan
$nv = Call POST ("/plans/$planId/versions") @{ from_version_id = $planVid; kind = "adjustment"; category = "施工图版"; reason = "验收：调整版" }
$nvid = $nv.data.version_id
Check "新建调整版" ($nvid -gt 0) ("version_id=" + $nvid)
$sub = Call POST ("/plans/$planId/versions/$nvid/submit") @{ biz_type = "plan_submit"; reason = "验收提交" }
$flowId = $sub.data.flow_id
Check "提交审批" ($flowId -gt 0) ("flow_id=" + $flowId)
$flow = Call GET ("/flows/" + $flowId)
Check "审批详情" ($flow.data.flow.state -eq "pending") ("state=" + $flow.data.flow.state + " steps=" + $flow.data.steps.Count)
$pending = (Call GET "/flows/pending").data
Check "待办列表" ($pending.Count -ge 1) ("count=" + $pending.Count)
Call POST ("/flows/" + $flowId + "/approve") @{ comment = "同意" } | Out-Null
$flow2 = Call GET ("/flows/" + $flowId)
Check "审批通过" ($flow2.data.flow.state -eq "approved") ("state=" + $flow2.data.flow.state)
$bl = Call POST ("/plans/$planId/versions/$nvid/baseline")
Check "设为基线" ($bl.data.ok -eq $true)
$cmp = (Call GET ("/plans/" + $planId + "/compare?a=" + $planVid + "&b=" + $nvid)).data
Check "版本对比" ($cmp.Count -gt 0) ("rows=" + $cmp.Count)

Write-Host "== 6. 看板 ==" -ForegroundColor Cyan
foreach ($k in @("project", "node", "std", "org")) {
    $rows = (Call GET ("/boards/" + $k)).data
    Check ("看板 " + $k) ($rows.Count -gt 0) ("rows=" + $rows.Count)
}
$bf = Join-Path $env:TEMP "acc_board.xlsx"
Invoke-WebRequest -Uri "$base/boards/project/export" -Headers @{ Authorization = "Bearer $script:tk" } -OutFile $bf | Out-Null
Check "看板导出 Excel" ((Get-Item $bf).Length -gt 1000) ("bytes=" + (Get-Item $bf).Length)

Write-Host "== 7. 系统管理 ==" -ForegroundColor Cyan
$users = Call GET "/users"
Check "用户列表" ($users.data.users.Count -gt 0) ("count=" + $users.data.users.Count)
$roles = (Call GET "/roles").data
Check "角色列表" ($roles.Count -gt 0) ("count=" + $roles.Count)
$perms = (Call GET "/perms").data
Check "权限点" ($perms.Count -gt 10) ("count=" + $perms.Count)
$audit = Call GET "/audit?page=1&size=10"
Check "审计日志" ($audit.data.total -gt 0) ("total=" + $audit.data.total)
$planFlows = (Call GET ("/plans/" + $planId + "/flows")).data
Check "计划流程记录" ($planFlows.Count -ge 1) ("count=" + $planFlows.Count)

Write-Host ""
if ($script:fail -eq 0) { Write-Host ("全部通过：" + $script:pass + " 项") -ForegroundColor Green; exit 0 }
else { Write-Host ("失败 " + $script:fail + " 项 / 通过 " + $script:pass + " 项") -ForegroundColor Red; exit 1 }


