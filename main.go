package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: stopwatch <秒数>")
		fmt.Fprintln(os.Stderr, "  睡眠指定秒数并报告实际耗时，用来校准计时。")
		os.Exit(2)
	}
	d, err := time.ParseDuration(os.Args[1] + "s")
	if err != nil {
		fmt.Fprintln(os.Stderr, "秒数不合法")
		os.Exit(1)
	}
	sw := New()
	sw.Start()
	time.Sleep(d)
	got := sw.Stop()
	fmt.Printf("要求睡 %v，实际 %v\n", d, got)
}
