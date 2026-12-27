# go-stopwatch

`sleep 5` 完了一点反馈都没有，到底真睡了五秒还是卡住了？

## 用法

```bash
go-stopwatch 1.5   # 睡眠 1.5 秒并报告实际耗时
```

库里的 `Stopwatch` 提供 `Start` / `Stop` / `Reset` / `Elapsed`，
多次 Start-Stop 的时间会累加。
