package main

import "time"

// Stopwatch 一个能暂停/继续的秒表。now 默认用 time.Now，测试时可替换成假时钟。
type Stopwatch struct {
	now     func() time.Time
	start   time.Time
	elapsed time.Duration
	running bool
}

func New() *Stopwatch {
	return &Stopwatch{now: time.Now}
}

// Start 开始计时（或继续之前暂停的）
func (s *Stopwatch) Start() {
	if s.running {
		return
	}
	s.start = s.now()
	s.running = true
}

// Stop 暂停，已经走过的时间累计到 elapsed
func (s *Stopwatch) Stop() time.Duration {
	if !s.running {
		return s.elapsed
	}
	s.elapsed += s.now().Sub(s.start)
	s.running = false
	return s.elapsed
}

// Reset 清掉所有计时
func (s *Stopwatch) Reset() {
	s.elapsed = 0
	s.running = false
}

// Elapsed 当前已经过的时间，秒表在跑也算上未停的部分
func (s *Stopwatch) Elapsed() time.Duration {
	if s.running {
		return s.elapsed + s.now().Sub(s.start)
	}
	return s.elapsed
}
