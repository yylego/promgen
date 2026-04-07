[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/promgen/release.yml?branch=main&label=BUILD)](https://github.com/yylego/promgen/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/promgen)](https://pkg.go.dev/github.com/yylego/promgen)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/promgen/main.svg)](https://coveralls.io/github/yylego/promgen?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/promgen.svg)](https://github.com/yylego/promgen/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/promgen)](https://goreportcard.com/report/github.com/yylego/promgen)

# promgen

Code generation package that produces type-safe Go wrappers around Prometheus metric vectors, eliminating string-based mistakes at compile time with zero cost.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) END: LANGUAGE NAVIGATION -->

## Main Features

🎯 **Type-Safe Labels**: Define Prometheus labels as Go struct fields, catch mistakes at compile time
⚡ **Zero Runtime Cost**: Generated code invokes `WithLabelValues()` without reflection
🔄 **Multiple Metric Types**: Supports GaugeVec, CounterVec, HistogramVec, and SummaryVec
📋 **Labels() Method**: Each param struct auto-includes a `Labels() map[string]string` method
🔧 **Simple API**: One `Gen()` invocation generates multiple vec types into a single output

---

## Installation

```bash
go get github.com/yylego/promgen
```

---

## The Issue

When using Prometheus vec metrics, labels are string-based and sequence-dependent:

```go
// Dangerous: wrong sequence causes silent data corruption
vec.WithLabelValues(endpoint, serviceName, statusCode) // WRONG sequence!
vec.WithLabelValues(serviceName, endpoint, statusCode) // Correct sequence
```

## The Fix

promgen generates type-safe wrappers. Define metrics once, generate code, and use struct fields:

```go
// Step 1: Define metric items and generate in a test file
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

The generated code provides compile-time safe usage:

```go
// Step 2: Use the generated type-safe vec
vec := NewRequestCounterVec(prometheus.CounterOpts{
    Namespace: "myapp",
    Subsystem: "http",
    Name:      "requests_total",
    Help:      "HTTP requests count",
})

// Type-safe: fields cannot be in wrong sequence
vec.With(&RequestCounterParam{
    ServiceName: "auth",
    Endpoint:    "/login",
    StatusCode:  "200",
}).Inc()
```

---

## Supported Metric Types

| Method | Prometheus Type | Access Method |
| --- | --- | --- |
| `GenGaugeCode()` | `prometheus.GaugeVec` | `.With(param)` |
| `GenCounterCode()` | `prometheus.CounterVec` | `.With(param)` |
| `GenHistogramCode()` | `prometheus.HistogramVec` | `.With(param)` |
| `GenSummaryCode()` | `prometheus.SummaryVec` | `.With(param)` |

## Generated Code Structure

Each generation produces:

1. **Param struct** with string fields matching Prometheus labels
2. **Labels() method** on the param struct, returning `map[string]string`
3. **Vec struct** containing `*prometheus.XxxVec`
4. **NewXxx() function** that creates, registers, and returns the vec
5. **With() method** accepting the param struct, returning the native Prometheus type
6. **Gen() function** that writes formatted code to file with auto-detected package name

## Comparison with gotoprom

| Feature | promgen | gotoprom |
| --- | --- | --- |
| Mechanism | Compile-time code generation | Runtime reflection |
| Performance | Zero overhead (native calls) | ~3x cost on increment |
| Type safe | Yes (compile-time) | Yes (runtime) |
| Dependencies | None (just generates strings) | Needs reflection |

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes with comprehensive tests
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`) ensuring backward compatible code
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) END: STANDARD PROJECT FOOTER -->

---

## GitHub Stars

[![Stargazers](https://starchart.cc/yylego/promgen.svg?variant=adaptive)](https://starchart.cc/yylego/promgen)
