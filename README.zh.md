[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/promgen/release.yml?branch=main&label=BUILD)](https://github.com/yylego/promgen/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/promgen)](https://pkg.go.dev/github.com/yylego/promgen)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/promgen/main.svg)](https://coveralls.io/github/yylego/promgen?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/promgen.svg)](https://github.com/yylego/promgen/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/promgen)](https://goreportcard.com/report/github.com/yylego/promgen)

# promgen

代码生成工具，为 Prometheus 指标向量生成类型安全的 Go 包装代码，在编译期消除字符串类型的错误，零运行时开销。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

## 核心特性

🎯 **类型安全标签**: 将 Prometheus 标签定义为 Go 结构体字段，编译期捕获错误
⚡ **零运行时开销**: 生成的代码直接调用 `WithLabelValues()`，无反射开销
🔄 **四种指标类型**: 支持 GaugeVec、CounterVec、HistogramVec 和 SummaryVec
📋 **Labels() 方法**: 每个参数结构体自动包含 `Labels() map[string]string` 方法
🔧 **简洁 API**: 一次 `Gen()` 调用生成多种 vec 类型到同一个文件

---

## 安装

```bash
go get github.com/yylego/promgen
```

---

## 痛点

使用 Prometheus 的 vec 指标时，标签是基于字符串的且依赖顺序：

```go
// 危险：顺序错误会导致数据静默错乱
vec.WithLabelValues(endpoint, serviceName, statusCode) // 顺序错了！
vec.WithLabelValues(serviceName, endpoint, statusCode) // 正确顺序
```

## 解决方案

promgen 生成类型安全的包装代码。定义指标项，一次生成代码，使用结构体字段：

```go
// 第 1 步：在测试文件中定义指标项并生成
promgen.Gen(outputPath,
    &promgen.MetricType{
        Item: &promgen.MetricItem{
            Fields: promgen.MetricFields{
                {FieldName: "ServiceName", MetricTag: "svc_name"},
                {FieldName: "Endpoint",    MetricTag: "endpoint"},
                {FieldName: "StatusCode",  MetricTag: "status_code"},
            },
            ClassName: "RequestCounterVec",
            ParamName: "RequestCounterParam",
        },
        Type: promgen.COUNTER,
    },
)
```

生成的代码提供编译期安全的使用方式：

```go
// 第 2 步：使用生成的类型安全 vec
vec := NewRequestCounterVec(prometheus.CounterOpts{
    Namespace: "myapp",
    Subsystem: "http",
    Name:      "requests_total",
    Help:      "HTTP requests count",
})

// 类型安全：字段不可能顺序搞错
vec.With(&RequestCounterParam{
    ServiceName: "auth",
    Endpoint:    "/login",
    StatusCode:  "200",
}).Inc()
```

---

## 支持的指标类型

| 方法 | Prometheus 类型 | 访问方法 |
| --- | --- | --- |
| `GenGaugeCode()` | `prometheus.GaugeVec` | `.With(param)` |
| `GenCounterCode()` | `prometheus.CounterVec` | `.With(param)` |
| `GenHistogramCode()` | `prometheus.HistogramVec` | `.With(param)` |
| `GenSummaryCode()` | `prometheus.SummaryVec` | `.With(param)` |

## 生成代码的结构

每次生成会产出：

1. **参数结构体** — 字符串字段对应 Prometheus 标签
2. **Labels() 方法** — 返回 `map[string]string`
3. **Vec 包装结构体** — 包含 `*prometheus.XxxVec`
4. **NewXxx() 构造函数** — 创建、注册并返回 vec
5. **With() 方法** — 接受参数结构体，返回原生 Prometheus 类型
6. **Gen() 函数** — 将格式化代码写入文件，自动检测包名

## 与 gotoprom 的对比

| 特性 | promgen | gotoprom |
| --- | --- | --- |
| 机制 | 编译期代码生成 | 运行时反射 |
| 性能 | 零额外开销（原生调用） | 递增操作约 3 倍开销 |
| 类型安全 | 是（编译期） | 是（运行时） |
| 依赖 | 无（仅生成字符串） | 需要反射机制 |

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->

## 📄 许可证

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改并编写全面的测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）确保向后兼容的代码
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) END: STANDARD PROJECT FOOTER -->

---

## GitHub 标星点赞

[![Stargazers](https://starchart.cc/yylego/promgen.svg?variant=adaptive)](https://starchart.cc/yylego/promgen)
