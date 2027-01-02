package integration

import (
	"sort"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

type perfApp struct {
	engine.NoOpApplication
	count atomic.Int64
	done  chan struct{}
	want  int64
	reply chan *fixmsg.FixMessage
}

func (a *perfApp) OnMessage(msg *fixmsg.FixMessage, _ string) {
	if a.reply != nil {
		select {
		case a.reply <- msg:
		default:
		}
		return
	}
	if a.done != nil && a.count.Add(1) == a.want {
		close(a.done)
	}
}

func BenchmarkE2E_TCP_Throughput(b *testing.B) {
	app := &perfApp{want: int64(b.N), done: make(chan struct{})}
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	mse.SetApplication(app)
	if err := mse.Start(); err != nil {
		b.Fatal(err)
	}
	defer mse.Stop()

	initEng := engine.NewFixEngine(network.NewInitiator(mse.Acceptor.AddrString()))
	initEng.SenderCompID = "CL_PERF"
	initEng.TargetCompID = "SV_PERF"
	initEng.DisablePersistMessages = true
	initEng.SetupComponents(state.NewStateMachine(), nil)
	defer initEng.Close()

	if err := initEng.Connect(); err != nil {
		b.Fatal(err)
	}
	if err := initEng.SendMessage(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:    "A",
		fixmsg.TagHeartBtInt: "30",
	})); err != nil {
		b.Fatal(err)
	}

	var srvEng *engine.FixEngine
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var ok bool
		if srvEng, ok = mse.GetSession("FIX.4.4:SV_PERF:CL_PERF"); ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if srvEng == nil {
		b.Fatal("server session did not register")
	}
	srvEng.Proc.Register("D", func(m *fixmsg.FixMessage) error { return nil })

	order := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType: "D",
		fixmsg.TagClOrdID: "ORD-PERF",
		fixmsg.TagSymbol:  "AAPL",
	})

	b.ReportAllocs()
	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		delete(order.FixFragment, fixmsg.TagMsgSeqNum)
		if err := initEng.SendMessage(order); err != nil {
			b.Fatal(err)
		}
	}
	select {
	case <-app.done:
	case <-time.After(10 * time.Second):
		b.Fatalf("timed out waiting for %d messages (got %d)", b.N, app.count.Load())
	}
	elapsed := time.Since(start)
	b.StopTimer()
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "msgs/s")
}

func BenchmarkE2E_TCP_RoundTripLatency(b *testing.B) {
	cliApp := &perfApp{reply: make(chan *fixmsg.FixMessage, 1)}
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	mse.SetStoreFactory(func(string) store.Store { return nil })
	if err := mse.Start(); err != nil {
		b.Fatal(err)
	}
	defer mse.Stop()

	initEng := engine.NewFixEngine(network.NewInitiator(mse.Acceptor.AddrString()))
	initEng.SenderCompID = "CL_RTT"
	initEng.TargetCompID = "SV_RTT"
	initEng.DisablePersistMessages = true
	initEng.SetApplication(cliApp)
	initEng.SetupComponents(state.NewStateMachine(), nil)
	initEng.Proc.Register("8", func(m *fixmsg.FixMessage) error { return nil })
	defer initEng.Close()

	if err := initEng.Connect(); err != nil {
		b.Fatal(err)
	}
	if err := initEng.SendMessage(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:    "A",
		fixmsg.TagHeartBtInt: "30",
	})); err != nil {
		b.Fatal(err)
	}

	var srvEng *engine.FixEngine
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var ok bool
		if srvEng, ok = mse.GetSession("FIX.4.4:SV_RTT:CL_RTT"); ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if srvEng == nil {
		b.Fatal("server session did not register")
	}
	srvEng.DisablePersistMessages = true
	srvEng.Proc.Register("D", func(m *fixmsg.FixMessage) error {
		return srvEng.SendMessage(fixmsg.NewFixMessageFromMap(map[int]string{
			fixmsg.TagMsgType: "8",
			37:                "EX-1",
		}))
	})

	order := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType: "D",
		fixmsg.TagClOrdID: "ORD-RTT",
		fixmsg.TagSymbol:  "AAPL",
	})
	latencies := make([]time.Duration, 0, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		delete(order.FixFragment, fixmsg.TagMsgSeqNum)
		t0 := time.Now()
		if err := initEng.SendMessage(order); err != nil {
			b.Fatal(err)
		}
		select {
		case <-cliApp.reply:
		case <-time.After(2 * time.Second):
			b.Fatal("timed out waiting for ExecutionReport")
		}
		latencies = append(latencies, time.Since(t0))
	}
	b.StopTimer()

	if len(latencies) > 0 {
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		p50 := latencies[len(latencies)*50/100]
		p95 := latencies[len(latencies)*95/100]
		p99 := latencies[len(latencies)*99/100]
		b.ReportMetric(float64(p50.Microseconds()), "p50_us")
		b.ReportMetric(float64(p95.Microseconds()), "p95_us")
		b.ReportMetric(float64(p99.Microseconds()), "p99_us")
	}
}

func BenchmarkE2E_MTLS_Throughput(b *testing.B) {
	dir := b.TempDir()
	caFile, srvCert, srvKey, cliCert, cliKey := generateMTLSCerts(&testing.T{}, dir)

	app := &perfApp{want: int64(b.N), done: make(chan struct{})}
	mse, err := engine.NewMultiSessionEngineFromSettings("127.0.0.1:0", engine.SessionSettings{
		SSLCertFile:            srvCert,
		SSLKeyFile:             srvKey,
		SSLCAFile:              caFile,
		DisablePersistMessages: true,
	})
	if err != nil {
		b.Fatal(err)
	}
	mse.SetApplication(app)
	if err := mse.Start(); err != nil {
		b.Fatal(err)
	}
	defer mse.Stop()

	initEng, err := engine.NewFixEngineFromSettings(engine.SessionSettings{
		BeginString:            "FIX.4.4",
		SenderCompID:           "CL_MTLS",
		TargetCompID:           "SV_MTLS",
		ConnectAddr:            mse.Acceptor.AddrString(),
		SSLCertFile:            cliCert,
		SSLKeyFile:             cliKey,
		SSLCAFile:              caFile,
		DisablePersistMessages: true,
	})
	if err != nil {
		b.Fatal(err)
	}
	defer initEng.Store.Close()
	defer initEng.Close()

	if err := initEng.Connect(); err != nil {
		b.Fatal(err)
	}
	if err := initEng.SendMessage(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:    "A",
		fixmsg.TagHeartBtInt: "30",
	})); err != nil {
		b.Fatal(err)
	}

	var srvEng *engine.FixEngine
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var ok bool
		if srvEng, ok = mse.GetSession("FIX.4.4:SV_MTLS:CL_MTLS"); ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if srvEng == nil {
		b.Fatal("mTLS server session did not register")
	}
	srvEng.Proc.Register("D", func(m *fixmsg.FixMessage) error { return nil })

	order := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType: "D",
		fixmsg.TagClOrdID: "ORD-MTLS",
		fixmsg.TagSymbol:  "AAPL",
	})

	b.ReportAllocs()
	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		delete(order.FixFragment, fixmsg.TagMsgSeqNum)
		if err := initEng.SendMessage(order); err != nil {
			b.Fatal(err)
		}
	}
	select {
	case <-app.done:
	case <-time.After(10 * time.Second):
		b.Fatalf("timed out waiting for %d mTLS messages (got %d)", b.N, app.count.Load())
	}
	elapsed := time.Since(start)
	b.StopTimer()
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "msgs/s")
}
