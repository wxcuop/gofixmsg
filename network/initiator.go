package network

import (
	"context"
	"crypto/tls"
	"net"
	"sync"
	"time"
)

// Initiator dials a remote address (with optional failover hosts) and establishes a connection.
type Initiator struct {
	Addr          string
	FailoverAddrs []string
	Timeout       time.Duration
	TLSConfig     *tls.Config
	addrMu        sync.Mutex
	nextAddrIdx   int
}

// NewInitiator creates a new Initiator with default 5-second timeout.
func NewInitiator(addr string) *Initiator {
	return &Initiator{Addr: addr, Timeout: 5 * time.Second}
}

// WithTLS sets the TLS configuration for the connection.
func (i *Initiator) WithTLS(cfg *tls.Config) *Initiator {
	i.TLSConfig = cfg
	return i
}

// WithFailoverAddrs configures backup host:port addresses tried round-robin on Connect.
func (i *Initiator) WithFailoverAddrs(addrs ...string) *Initiator {
	i.FailoverAddrs = append([]string(nil), addrs...)
	return i
}

func (i *Initiator) nextDialAddr() string {
	i.addrMu.Lock()
	defer i.addrMu.Unlock()
	if len(i.FailoverAddrs) == 0 {
		return i.Addr
	}
	total := 1 + len(i.FailoverAddrs)
	idx := i.nextAddrIdx % total
	i.nextAddrIdx++
	if idx == 0 {
		return i.Addr
	}
	return i.FailoverAddrs[idx-1]
}

// Connect establishes a connection to the remote address.
// Returns a Conn wrapper with 8192-byte buffering.
func (i *Initiator) Connect() (*Conn, error) {
	if i.Timeout == 0 {
		i.Timeout = 5 * time.Second
	}
	dialAddr := i.nextDialAddr()
	conn, err := net.DialTimeout("tcp", dialAddr, i.Timeout)
	if err != nil {
		return nil, err
	}
	if i.TLSConfig != nil {
		tlsCfg := i.TLSConfig.Clone()
		if tlsCfg.ServerName == "" && !tlsCfg.InsecureSkipVerify {
			if host, _, err := net.SplitHostPort(dialAddr); err == nil && host != "" {
				tlsCfg.ServerName = host
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), i.Timeout)
		defer cancel()
		tlsConn := tls.Client(conn, tlsCfg)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			conn.Close()
			return nil, err
		}
		return NewConn(tlsConn), nil
	}
	return NewConn(conn), nil
}
