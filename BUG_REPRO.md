# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

温度超标之后一条告警都不出，记录读数接口还直接 500，帮我修掉。

现象：

1. 给温控货柜批次记录一条超出阈值的温度读数：柜子确实按规则二被告警并冻结（查回来 status=frozen），但 HTTP 记录读数接口返回 500，响应体是一串带前缀的错误文本，而不是原本的 200 + alarmed=true。
2. 后台监控任务把队列排干之后，一条告警都没有收集到（本次返回的告警是空的，历史告警也是空的），尽管对应批次已经冻结。也就是说在途保障的告警上报整条链路是哑的。
3. 已冻结批次再来一条读数时，接口同样返回 500，而不是原本的 409。
4. 调用方本来是用哨兵错误区分「这是超阈值告警」和「这个柜子已经冻结」的，现在两种情况都认不出来，只能去比错误字符串。
5. 域层本身是好的：直接对批次对象记录一条超阈值读数会正常返回超阈值哨兵错误，告警时间和冻结时间都写上了，阈值校验也正常。

复现：创建一个阈值 0..10 的温控批次，先记一条 5 度的正常读数，再记一条 99 度的读数，看接口状态码和返回体；另外把这条超标读数投进后台监控队列跑一次排干，看收集到几条告警。

期望行为：
- 记录超阈值读数返回的失败必须能被调用方用哨兵错误识别出来（errors.Is 可匹配到 container.ErrThresholdBreached），不需要比错误文本；
- 对已冻结批次记录读数返回的失败必须能被识别成 container.ErrContainerFrozen；
- HTTP 记录读数接口在超阈值时返回 200 并给出 status=frozen、alarmed=true，对已冻结批次返回 409；
- 后台监控排干队列时必须为每次超阈值收集一条告警（带批次号和订舱号），正常读数不产生告警，已冻结批次不再重复告警；
- 正常读数继续返回成功，未知批次号继续按未找到处理、且不能被误认成告警。

仓库里已有的测试能覆盖到这个行为。修完请保证 go test -timeout=120s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-a1047b-t017-02
- 仓库地址：https://github.com/11DingKing/go-a1047b-t017-02.git
- parent SHA：4864600f4ce0e1bd02191d9cb44f9bfab44fcf98

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-a1047b-t017-02.git bug-repro
cd bug-repro
git checkout --detach 4864600f4ce0e1bd02191d9cb44f9bfab44fcf98
go test -timeout=120s ./internal/application/service/ -run "^TestRecordReading(BreachIsIdentifiableAsThresholdBreach|OnFrozenBatchIsIdentifiableAsFrozen|InRangeReportsNoError|OnUnknownBatchReportsNotFound)$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/application/service/ -run "^TestRecordReading(BreachIsIdentifiableAsThresholdBreach|OnFrozenBatchIsIdentifiableAsFrozen|InRangeReportsNoError|OnUnknownBatchReportsNotFound)$" -count=1 -v
=== RUN   TestRecordReadingBreachIsIdentifiableAsThresholdBreach
    monitoring_alarm_test.go:38: breach must be identifiable as container.ErrThresholdBreached, got record reading on batch MB-1: temperature reading breached threshold; container alarmed and frozen
--- FAIL: TestRecordReadingBreachIsIdentifiableAsThresholdBreach (0.00s)
=== RUN   TestRecordReadingOnFrozenBatchIsIdentifiableAsFrozen
    monitoring_alarm_test.go:64: reading on a frozen batch must be identifiable as container.ErrContainerFrozen, got record reading on batch MB-2: container batch is frozen, no further operations allowed
--- FAIL: TestRecordReadingOnFrozenBatchIsIdentifiableAsFrozen (0.00s)
=== RUN   TestRecordReadingInRangeReportsNoError
--- PASS: TestRecordReadingInRangeReportsNoError (0.00s)
=== RUN   TestRecordReadingOnUnknownBatchReportsNotFound
--- PASS: TestRecordReadingOnUnknownBatchReportsNotFound (0.00s)
FAIL
FAIL	github.com/arcticfreight/dispatch/internal/application/service	0.025s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/application/service/ -run "^TestRecordReading(BreachIsIdentifiableAsThresholdBreach|OnFrozenBatchIsIdentifiableAsFrozen|InRangeReportsNoError|OnUnknownBatchReportsNotFound)$" -count=1 -v
=== RUN   TestRecordReadingBreachIsIdentifiableAsThresholdBreach
    monitoring_alarm_test.go:38: breach must be identifiable as container.ErrThresholdBreached, got record reading on batch MB-1: temperature reading breached threshold; container alarmed and frozen
--- FAIL: TestRecordReadingBreachIsIdentifiableAsThresholdBreach (0.00s)
=== RUN   TestRecordReadingOnFrozenBatchIsIdentifiableAsFrozen
    monitoring_alarm_test.go:64: reading on a frozen batch must be identifiable as container.ErrContainerFrozen, got record reading on batch MB-2: container batch is frozen, no further operations allowed
--- FAIL: TestRecordReadingOnFrozenBatchIsIdentifiableAsFrozen (0.00s)
=== RUN   TestRecordReadingInRangeReportsNoError
--- PASS: TestRecordReadingInRangeReportsNoError (0.00s)
=== RUN   TestRecordReadingOnUnknownBatchReportsNotFound
--- PASS: TestRecordReadingOnUnknownBatchReportsNotFound (0.00s)
FAIL
FAIL	github.com/arcticfreight/dispatch/internal/application/service	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s ./internal/application/service/ -run '^TestRecordReading(BreachIsIdentifiableAsThresholdBreach|OnFrozenBatchIsIdentifiableAsFrozen|InRangeReportsNoError|OnUnknownBatchReportsNotFound)$' -count=1 -v
   go test -timeout=120s ./internal/infrastructure/tasks/ -run '^TestMonitorProcessesReadingsAndRaisesAlarm$' -count=1 -v
2. 全量回归通过：go test -timeout=120s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开行为：记录读数返回的错误链与 sentinel（errors.Is 匹配 container.ErrThresholdBreached / container.ErrContainerFrozen，不断言错误文本）、批次冻结状态、后台监控收集到的告警条数与内容、HTTP 状态码 200/409/未找到；覆盖「超阈值」「已冻结」「正常读数」「未知批次」四条路径
6. 不得通过修改或跳过测试、放宽断言使结果变绿
