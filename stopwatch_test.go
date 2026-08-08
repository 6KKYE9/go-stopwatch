package main

import (
	"testing"
	"time"
)

// 假时钟：手动往前拨
type fakeClock struct {
	t time.Time
}

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func TestStopwatch(t *testing.T) {
	c := &fakeClock{t: time.Unix(0, 0)}
	sw := New()
	sw.now = c.Now

	sw.Start()
	c.advance(2 * time.Second)
	sw.Stop()
	if sw.Elapsed() != 2*time.Second {
		t.Errorf("第一次该 2s，得到 %v", sw.Elapsed())
	}

	// 继续计时再 3 秒
	sw.Start()
	c.advance(3 * time.Second)
	sw.Stop()
	if sw.Elapsed() != 5*time.Second {
		t.Errorf("累计该 5s，得到 %v", sw.Elapsed())
	}

	// 没在跑时 Elapsed 不变
	if sw.Elapsed() != 5*time.Second {
		t.Errorf("暂停后不该变，得到 %v", sw.Elapsed())
	}

	sw.Reset()
	if sw.Elapsed() != 0 {
		t.Errorf("reset 后该是 0，得到 %v", sw.Elapsed())
	}
}

func TestRunningElapsed(t *testing.T) {
	c := &fakeClock{t: time.Unix(0, 0)}
	sw := New()
	sw.now = c.Now
	sw.Start()
	c.advance(1500 * time.Millisecond)
	if sw.Elapsed() != 1500*time.Millisecond {
		t.Errorf("跑着也该能读到 1.5s，得到 %v", sw.Elapsed())
	}
}
