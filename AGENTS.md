# 4zgears — 4zrcin 的扫描引擎

## 这个仓是什么

[chainreactors/sdk](https://github.com/chainreactors/sdk) 的 fork，模块路径仍是 `github.com/chainreactors/sdk`。它是读规则、跑规则的代码：`fingers` 做指纹匹配，`neutron` 编译并执行 POC 模板，`gogo`、`spray`、`zombie` 是三个各自独立的 Go 模块。仓库里没有一条规则，规则在 [templates](https://github.com/c1ayooo/templates)。在 4zrcin 里的位置见 [仓库地图](https://github.com/c1ayooo/4zrcin#仓库地图)。

## 动手前必读

`README.md`（它讲了和 templates、cyber-harness 的关系）。

## 硬规则

- 上游加纯新增。到目前为止本 fork 只加过 `additions.go` 这类新文件；改上游已有的文件之前，先想能不能放进新文件。
- 引擎与外壳两个仓的 `go.mod` 各有几行 `replace` 钉着本仓的某个提交。改了导出面，两边要一起换版本号；只加不改就不用。
- `gogo`、`spray`、`zombie` 各有自己的 `go.mod`，在根目录跑的命令管不到它们。
- 运行中的引擎集可以被就地增删（`AddPocs`、`RemovePocs`、`AddFingers`、`RemoveFingers`，之后要 `Reload`）。引擎的增改没有锁：并发匹配时改它，是数据竞争。

## 取向

同上游 cyber-harness 的 [AGENTS.md](https://github.com/chainreactors/cyber-harness/blob/master/AGENTS.md)：宁删不加抽象。

## 交付纪律

提交前跑 `go build ./...` 和 `go test ./...`；动了嵌套的模块就进到那个目录里再跑一遍。提交信息说清为什么改。
