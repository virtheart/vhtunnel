package proxy

import (
	"net"
	"sync/atomic"
)

type StatsConn struct {
	net.Conn
	rx *int64
	tx *int64
}

func NewStatsConn(conn net.Conn, rx, tx *int64) *StatsConn {
	return &StatsConn{
		Conn: conn,
		rx:   rx,
		tx:   tx,
	}
}

func (c *StatsConn) Read(b []byte) (n int, err error) {
	n, err = c.Conn.Read(b)
	if n > 0 {
		atomic.AddInt64(c.rx, int64(n))
	}
	return
}

func (c *StatsConn) Write(b []byte) (n int, err error) {
	n, err = c.Conn.Write(b)
	if n > 0 {
		atomic.AddInt64(c.tx, int64(n))
	}
	return
}
