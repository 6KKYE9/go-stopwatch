# go-stopwatch

零依赖的可暂停秒表工具。核心逻辑支持注入假时钟，方便测试。

## 用法

```bash
go-stopwatch 1.5   # 睡眠 1.5 秒并报告实际耗时
```

库里的 `Stopwatch` 提供 `Start` / `Stop` / `Reset` / `Elapsed`，
多次 Start-Stop 的时间会累加。
