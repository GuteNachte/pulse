package alerts

import (
	"testing"
	"time"
)

// 重要告警邮件补投：间隔 1/5 分钟、上限 2 次（初次发送之外），超界不补投。
func TestEmailRetryDelay(t *testing.T) {
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{1, time.Minute},
		{2, 5 * time.Minute},
		{3, 0},
		{0, 0},
	}
	for _, c := range cases {
		if got := emailRetryDelay(c.attempt); got != c.want {
			t.Fatalf("emailRetryDelay(%d) = %v, want %v", c.attempt, got, c.want)
		}
	}
	if emailRetryMaxAttempts != 2 {
		t.Fatalf("emailRetryMaxAttempts changed: %d", emailRetryMaxAttempts)
	}
}
