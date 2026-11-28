# 4zgears

规则引擎，是 [chainreactors/sdk](https://github.com/chainreactors/sdk) 的 fork，原名 `c1ayooo/sdk`。

在 4zrcin 里它是扫描引擎：[cyber-harness](https://github.com/c1ayooo/cyber-harness) 用它建引擎，引擎与外壳两个仓的 `go.mod` 钉着它的某个提交。七个仓怎么分工见 [4zrcin 的仓库地图](https://github.com/c1ayooo/4zrcin#仓库地图)。

## 它是什么

4zgears 是读规则、跑规则的代码，仓库里没有一条规则：

- `fingers`：指纹匹配（HTTP / Socket）
- `neutron`：POC 模板的编译与执行
- `gogo`、`spray`、`zombie`：三个扫描器，各是独立的 Go module
- `pkg/association`：关联索引；`pkg/cyberhub`：远程数据源客户端

没有内嵌的指纹或 POC，也没有生成它们的步骤。`pkg/provider` 的 `EmbedProvider` 读的是依赖库 `chainreactors/fingers` 自己内嵌的那一份数据。

## 和 c1ayooo/templates 的关系

[c1ayooo/templates](https://github.com/c1ayooo/templates) 放规则，4zgears 放引擎。两个仓互不依赖：这里不导入 templates，templates 没有 `go.mod`，也不导入这里。它们只靠规则格式耦合，在 [cyber-harness](https://github.com/c1ayooo/cyber-harness) 里汇合。

| | templates | 4zgears |
| --- | --- | --- |
| 放什么 | 规则：指纹、POC、字典，都是 YAML 数据 | 引擎：解析和执行规则的 Go 库 |
| cyber-harness 怎么拿到它 | 子模块 `tools/templates`，跟踪维护分支 `4z/rules` | `go.mod` 里四行 `replace` |
| 怎么进 `scan` | 编译期由 `tools/resources` 编成资源包，嵌进二进制 | `scan` 用它建引擎，再把资源包装进去 |

规则进引擎有三条路：

1. **内置规则**：编在 `scan` 里。改一条内置规则，要重跑生成、重编 `scan`、重新分发节点。
2. **实例规则**：数据目录 `rules/` 下的指纹和 POC。节点上的积木 `exts/4zrules` 盯着这个目录，在没有扫描进行的时候调用这里的 `AddPocs`、`AddFingers`、`RemovePocs`、`RemoveFingers`，不重启就生效。
3. **远程规则**：上游的 CyberHub 通道（这里的 `pkg/cyberhub`，引擎里的 `--cyberhub-url`）。只覆盖指纹和 neutron 模板，仓库里没有服务端实现。

templates 决定查什么，4zgears 决定规则怎么读、怎么跑。规则里要出现新字段，得先在这里支持。

## 在自己的模块里使用

模块路径没有变，仍是 `github.com/chainreactors/sdk`，三个子模块是 `…/sdk/gogo`、`…/sdk/spray`、`…/sdk/zombie`。所以 `go get github.com/chainreactors/sdk` 拿到的是上游，不是这个 fork。要用这个 fork，在 `go.mod` 里加四行 `replace`：

```go
replace (
	github.com/chainreactors/sdk        => github.com/c1ayooo/4zgears        <版本>
	github.com/chainreactors/sdk/gogo   => github.com/c1ayooo/4zgears/gogo  <版本>
	github.com/chainreactors/sdk/spray  => github.com/c1ayooo/4zgears/spray <版本>
	github.com/chainreactors/sdk/zombie => github.com/c1ayooo/4zgears/zombie <版本>
)
```

`<版本>` 写提交对应的伪版本号，用 `go list -m github.com/c1ayooo/4zgears@<提交号>` 查得到，例如 `v0.3.4-0.20261128085002-6d95d1bd74c1`。四行的版本保持一致。三个子模块的 `go.mod` 里写的 `replace github.com/chainreactors/sdk => ..` 在它们作为依赖时不生效，所以第一行必须由使用方自己带上。cyber-harness 和 [4zrcin](https://github.com/c1ayooo/4zrcin) 各自带了这四行。

## 相对上游的增量

- `neutron.Engine.RemovePocs`、`fingers.Engine.RemoveFingers`：把规则从运行中的引擎里拿掉。在分支 `feat/rules-hot-reload` 上，供 cyber-harness 的 `exts/4zrules` 做规则热更新。

## 测试

```bash
go build ./...
go test ./fingers/ ./neutron/
```

单独检出这个仓就能跑，依赖用的是上游版本的 chainreactors 库。cyber-harness 和 4zrcin 隔着各自的 `replace` 编译它，依赖换成 c1ayooo 的 fork；要确认钉住的那个提交在它们那里也对，在引擎仓里跑 `go test github.com/chainreactors/sdk/neutron github.com/chainreactors/sdk/fingers`。

---

> 以下继承自上游 [chainreactors/sdk](https://github.com/chainreactors/sdk)，讲的是库本身的用法；安装一节换成了上面的 `replace` 写法。

统一的安全扫描工具 Go SDK，提供一致的接口设计。

## 概述

Chainreactors SDK 为多个安全扫描工具提供统一接口：

- **Fingers**: Web 指纹识别（HTTP/Socket）
- **Neutron**: POC/漏洞扫描
- **GoGo**: 集成指纹识别和 POC 检测的端口扫描
- **Spray**: HTTP 批量检测和路径爆破
- **Zombie**: 弱口令检测和未授权访问检测
- **Cyberhub Provider**: 统一远程数据源，导出指纹、alias 和 POC
- **Association**: 统一关联查询，从 finger、alias、template、CVE 等条件互相查找

详细文档见 [docs/](docs/README.md)。

## 安装

这个 fork 的模块路径仍是 `github.com/chainreactors/sdk`，直接 `go get` 拿到的是上游。要用这个仓库，按[在自己的模块里使用](#在自己的模块里使用)加 `replace`。

## 快速开始

### 通过 Client 使用（推荐）

Client 是 SDK 的统一入口，管理引擎生命周期、依赖注入和关联查询：

```go
import (
    "github.com/chainreactors/sdk/client"
    "github.com/chainreactors/sdk/pkg/cyberhub"
    "github.com/chainreactors/sdk/gogo"
)

// 创建 Client，共享 Provider，开启关联索引
provider := cyberhub.NewProvider("http://127.0.0.1:8080", "your_key")
c := client.New(
    client.WithProvider(provider),
    client.WithIndex(nil),  // 可选：开启关联查询
)
defer c.Close()

// 获取引擎 — 依赖自动注入
// GoGo 自动获得 Fingers + Neutron 引擎
gogoEng, _ := gogo.FromClient(c)
results, _ := gogoEng.Scan(gogo.NewContext().SetThreads(1000), "192.168.1.0/24", "80,443")

// 关联查询 — 扫描结果直接查关联 POC
for _, r := range results {
    related, _ := c.LookupByFinger(r.Frameworks.Names()...)
    // related.Templates — 关联的 POC
}
```

Client 的依赖注入关系：

```
GoGo  → 自动注入 Fingers + Neutron
Spray → 自动注入 Fingers
```

### 数据源（Provider）

所有数据通过 `types.Provider` 接口显式加载，支持多个数据源合并：

```go
import (
    "github.com/chainreactors/sdk/pkg/cyberhub"
    "github.com/chainreactors/sdk/pkg/provider"
)

// 内置 embed 数据
provider.NewEmbedProvider()

// 本地文件或目录
provider.NewFileProvider("fingers.yaml", "pocs/")

// 远程 URL
provider.NewURLProvider("https://example.com/fingers.yaml", "")

// CyberHub API
cyberhub.NewProvider(url, key)

// 多源合并：embed + CyberHub
client.New(client.WithProvider(
    provider.NewEmbedProvider(),
    cyberhub.NewProvider(url, key),
))
```

### 直接使用引擎

如果只需要单个引擎，可以跳过 Client 直接创建：

```go
// Fingers - 指纹识别
config := fingers.NewConfig().
    WithProvider(cyberhub.NewProvider("http://127.0.0.1:8080", "your_key"))
engine, _ := fingers.NewEngine(config)
frameworks, _ := engine.Match(httpResponseBytes)

// Neutron - POC 扫描
config := neutron.NewConfig().
    WithProvider(cyberhub.NewProvider("http://127.0.0.1:8080", "your_key"))
engine, _ := neutron.NewEngine(config)
for _, t := range engine.Get() {
    result, _ := t.Execute("http://target.com", nil)
}

// GoGo - 端口扫描（Provider 自动加载 Fingers 和 Neutron）
gogoConfig := gogo.NewConfig().
    WithProvider(cyberhub.NewProvider("http://127.0.0.1:8080", "your_key"))
gogoEngine, _ := gogo.NewEngine(gogoConfig)
results, _ := gogoEngine.Scan(gogo.NewContext(), "192.168.1.0/24", "80,443")

// Spray - HTTP 检测
sprayEngine, _ := spray.NewEngine(nil)
results, _ := sprayEngine.Check(spray.NewContext(), []string{"http://example.com"})

// Zombie - 弱口令检测
zombieEngine, _ := zombie.NewEngine(nil)
targets := []zombie.Target{{IP: "192.168.1.1", Port: "22", Service: "ssh"}}
results, _ := zombieEngine.Brute(zombie.NewContext(), targets, []string{"root"}, []string{"123456"})
```

## 架构设计

### 核心接口

SDK 采用四组件架构，定义在 `pkg/types/types.go`：

| 接口 | 职责 |
|------|------|
| **Engine** | `Execute(Context, Task) → chan Result`，实现具体扫描逻辑 |
| **Context** | 携带运行时配置（线程、超时、代理等） |
| **Task** | 定义扫描目标和参数 |
| **Result** | 返回扫描结果，通过 `TypedResult[T]` 实现类型安全 |

### Client 架构

```
              ┌──────────────────────────┐
              │         Client           │
              │  WithProvider / WithIndex │
              └────┬──────────┬──────────┘
                   │          │
         ┌─────────┤   ┌──────▼──────┐
         │         │   │ Index (可选) │
         │         │   └──────────────┘
    ┌────▼───┐ ┌───▼────┐ ┌───────┐ ┌────────┐ ┌────────┐
    │ Fingers │ │ Neutron │ │ GoGo  │ │ Spray  │ │ Zombie │
    └────────┘ └────────┘ └───────┘ └────────┘ └────────┘
```

- 引擎懒加载，首次访问时创建
- 依赖自动注入（GoGo ← Fingers + Neutron，Spray ← Fingers）
- 扩展引擎通过 `client.Register` 反向注册，Client 不直接导入 L2 引擎包
- Index 是可选的关联查询层，通过 `WithIndex` 开启

### 数据源

所有引擎支持双重加载模式：

- **本地模式**: 从嵌入数据或文件系统加载
- **远程模式**: 从 Cyberhub API 加载，支持过滤条件

## Client API

### Option

```go
client.WithProvider(provider)           // 共享 Cyberhub 数据源
client.WithResourceProvider(rp)         // 共享资源加载器
client.WithIndex(opts)                  // 开启关联索引（可选）
client.WithFingersConfig(cfg)           // 覆盖 Fingers 配置
client.WithNeutronConfig(cfg)           // 覆盖 Neutron 配置
gogo.WithClientConfig(cfg)              // 覆盖 GoGo 配置
spray.WithClientConfig(cfg)             // 覆盖 Spray 配置
zombie.WithClientConfig(cfg)            // 覆盖 Zombie 配置
```

### 引擎访问

```go
c.Fingers()  // *fingers.Engine
c.Neutron()  // *neutron.Engine
gogo.FromClient(c)     // *gogo.Engine
spray.FromClient(c)    // *spray.Engine
zombie.FromClient(c)   // *zombie.Engine
c.Engine("name")       // types.Engine，用于自定义注册引擎
```

### 关联查询

```go
c.Index()                    // 获取关联索引
c.Lookup(query)              // 通用查询
c.LookupResult(result)      // 从引擎结果查询关联
c.LookupByFinger("tomcat")  // 按指纹名查询
c.LookupByCVE("CVE-...")    // 按 CVE 查询
c.BuildIndex(ctx, opts...)   // 构建独立索引
```

## 配置

### 引擎配置

```go
// Fingers
fingers.NewConfig().
    WithProvider(provider).           // 通过 Provider 加载（CyberHub/Embed/File/URL）
    WithMatchDetail()                 // 开启匹配细节

// Neutron
neutron.NewConfig().
    WithProvider(provider).
    WithCapacity(10)                  // 并发限制

// GoGo
gogo.NewConfig().
    WithProvider(provider).           // 自动加载 Fingers + Neutron
    WithFingersEngine(fingersEng).    // 或手动注入
    WithNeutronEngine(neutronEng).
    WithCapacity(5000)

// Spray
spray.NewConfig().
    WithFingersEngine(fingersEng).
    WithMatchDetail().
    WithCapacity(3000)

// Zombie
zombie.NewConfig().
    WithCapacity(500)
```

### 运行时 Context

```go
// GoGo
gogo.NewContext().
    SetThreads(1000).
    SetVersionLevel(2).         // 0=被动, 1=基础, 2=深度, 3=全量
    SetExploit("all").          // none/all/known
    SetDelay(5)

// Spray
spray.NewContext().
    SetThreads(100).
    SetTimeout(10).
    SetCrawlPlugin(true).
    SetFinger(true)

// Zombie
zombie.NewContext().
    SetThreads(100).
    SetTimeout(5).
    SetTop(10)                  // 使用 top N 字典
```

### 数据筛选

```go
// 远程筛选（减少传输量）
filter := types.NewExportFilter().
    WithTags("cms", "rce").
    WithSources("github").
    WithSeverities("critical", "high").
    WithLimit(100)

provider := cyberhub.NewProvider(url, key).WithFilter(filter)

// 本地筛选（加载后过滤）
config := fingers.NewConfig().
    WithProvider(provider).
    WithFilter(func(f *fingers.FullFinger) bool {
        return f.Finger.Protocol == "http"
    })
```

## 命令行工具

`examples/` 目录提供了预构建的命令行工具：

```bash
cd examples
go build -o bin/fingers ./fingers
go build -o bin/neutron ./neutron
go build -o bin/gogo ./gogo
go build -o bin/spray ./spray
go build -o bin/cyberhub ./cyberhub
go build -o bin/association ./association
```

详细使用方法参见 [examples/README.md](examples/README.md)。

## 项目结构

- `client/` — 统一客户端（依赖注入、关联查询）
- `fingers/` — 指纹识别引擎
- `neutron/` — POC 扫描引擎
- `gogo/` — 端口扫描引擎（独立 Go module，反向注册到 Client）
- `spray/` — HTTP 检测引擎（独立 Go module，反向注册到 Client）
- `zombie/` — 弱口令检测引擎（独立 Go module，反向注册到 Client）
- `pkg/types/` — 核心接口（Engine / Provider / Context / Task / Result）
- `pkg/cyberhub/` — CyberHub 远程数据源
- `pkg/provider/` — 内置数据源（EmbedProvider / FileProvider / URLProvider）
- `pkg/association/` — 关联索引
- `examples/` — 示例程序
- `docs/` — 用户文档
    ├── quickstart.md    # 快速开始
    ├── concepts.md      # 核心概念
    ├── fingers.md       # Fingers 引擎
    ├── neutron.md       # Neutron 引擎
    ├── gogo.md          # GoGo 引擎
    ├── spray.md         # Spray 引擎
    ├── cyberhub.md      # Cyberhub 数据源
    └── association.md   # 关联查询
```

## 开发

### 运行测试

```bash
go test ./...
```

### 添加新引擎

1. 实现 `pkg/types` 中的 Engine / Context / Task / Result 接口
2. 在引擎包中调用 `client.Register(name, factory)` 反向注册
3. 提供 `WithClientConfig` / `FromClient` 这类类型安全的薄封装
4. 在 `examples/` 中添加示例

## License

MIT License

## 相关项目

- [templates](https://github.com/c1ayooo/templates) - 规则仓：指纹、POC、字典
- [cyber-harness](https://github.com/c1ayooo/cyber-harness) - 引擎仓，把规则和这个仓库装在一起
- [Fingers](https://github.com/chainreactors/fingers) - 指纹识别库
- [Neutron](https://github.com/chainreactors/neutron) - POC 框架
- [GoGo](https://github.com/chainreactors/gogo) - 端口扫描器
- [Spray](https://github.com/chainreactors/spray) - HTTP 扫描器
- [Zombie](https://github.com/chainreactors/zombie) - 弱口令检测
