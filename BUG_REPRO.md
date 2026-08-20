# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

服务站的数据分片达到大小上限后会生成轮转文件，文件明明还在磁盘上，但执行索引重建时这些新增记录全都没有被扫描到。先不要修改目标代码，请定位轮转命名和扫描筛选涉及的 Go 文件、符号及完整失效机制，并用定向测试和全量回归结果支撑结论。

## 含 Bug 版本

- 仓库：11DingKing/rider-rights-task-17
- 仓库地址：https://github.com/11DingKing/rider-rights-task-17.git
- parent SHA：d96778ac87c9142bcb955a9ff5fe2293108ca2c4

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/rider-rights-task-17.git bug-repro
cd bug-repro
git checkout --detach d96778ac87c9142bcb955a9ff5fe2293108ca2c4
go test ./internal/shard -run "^TestRotatedShardKeepsJSONLSuffix$" -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/shard -run "^TestRotatedShardKeepsJSONLSuffix$" -count=1
--- FAIL: TestRotatedShardKeepsJSONLSuffix (0.00s)
    task17_test.go:9: rotated path = "/data/items/2026-08-20.jsonl_001", want "/data/items/2026-08-20_001.jsonl"
FAIL
FAIL	riderguard/internal/shard	0.046s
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
$ go test ./internal/shard -run "^TestRotatedShardKeepsJSONLSuffix$" -count=1
--- FAIL: TestRotatedShardKeepsJSONLSuffix (0.00s)
    task17_test.go:9: rotated path = "/data/items/2026-08-20.jsonl_001", want "/data/items/2026-08-20_001.jsonl"
FAIL
FAIL	riderguard/internal/shard	0.003s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

先不要修改目标仓库代码。必须准确说明 internal/shard/naming.go 的 rotatedShardPath 如何生成扫描器不接受的后缀，以及 internal/shard/scanner.go 的 isShardDataFile 为什么会跳过轮转数据，结论包含具体文件、符号和完整因果机制；定向验证、相关包测试和全量回归结果必须与结论一致；诊断结束时目标仓库代码、测试和配置零改动，不得删除、跳过或削弱测试。
