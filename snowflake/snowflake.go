package snowflake

import (
	"strings"
	"sync"
	"time"
)

type snowInfo struct {
	mu         sync.Mutex
	lastTime   int64
	workID     int64
	num        int64
	timeOffset int64
}

func (s *snowInfo) NextID() int64 {
	s.mu.Lock()
	var num int64
	now := time.Now().UnixMilli()

	if now == s.lastTime {
		if s.num >= (1 << 12) {
			for now == s.lastTime {
				now = time.Now().UnixMilli()
			}
		} else {
			num = s.num
			s.num++
		}
	}
	if now > s.lastTime {
		s.lastTime = now
		s.num = 1
		num = 0
	}
	s.mu.Unlock()

	return ((now - s.timeOffset) << 22) | (s.workID << 12) | num
}

func NewWorker(workID int64, timeAfter time.Time) snowInfo {
	return snowInfo{
		timeOffset: timeAfter.UnixMilli(),
		workID:     workID,
	}
}

func ToBase62(n int64) string {
	var s strings.Builder
	for range 11 {
		tmp := byte(n % 62)
		n /= 62
		var c byte
		if tmp < 26 {
			c = tmp + 'A'
		} else if tmp < 52 {
			c = tmp + 'a' - 26
		} else {
			c = tmp + '0' - 52
		}
		s.WriteByte(c)
	}
	return s.String()
}

func FromBase62(s string) int64 {
	var ans int64
	for i := 10; i >= 0; i-- {
		var tmp byte
		if s[i] >= 'A' && s[i] <= 'Z' {
			tmp = s[i] - 'A'
		} else if s[i] >= 'a' && s[i] <= 'z' {
			tmp = s[i] - 'a' + 26
		} else {
			tmp = s[i] - '0' + 52
		}
		ans *= 62
		ans += int64(tmp)
	}
	return ans
}
