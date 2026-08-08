# go-stopwatch

时间戳到底是多少？倒计时还有几秒？别心算了，交给它。

## 用法

```bash
go-stopwatch 1.5   # 睡眠 1.5 秒并报告实际耗时
```

库里的 `Stopwatch` 提供 `Start` / `Stop` / `Reset` / `Elapsed`，
多次 Start-Stop 的时间会累加。
