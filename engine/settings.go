package engine

import (
	"crypto/tls"
	"fmt"
	"time"

	"github.com/wxcuop/gofixmsg/fixmsg/spec"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

// SessionSettings configures a FixEngine or MultiSessionEngine session without
// coupling engine to any specific config file format.
type SessionSettings struct {
	BeginString                   string
	DefaultApplVerID              string
	SenderCompID                  string
	TargetCompID                  string
	ConnectAddr                   string
	FailoverAddrs                 []string
	ListenAddr                    string
	HeartbeatInterval             int
	EnforceSeqNum                 bool
	MaxSendingTimeDrift           time.Duration
	StoreType                     string
	StorePath                     string
	SpecFile                      string
	AppSpecFile                   string
	SSLCertFile                   string
	SSLKeyFile                    string
	SSLCAFile                     string
	SSLServerName                 string
	SSLMinVersion                 string
	ResendRequestChunkSize        int
	EnableNextExpectedMsgSeqNum   bool
	EnableLastMsgSeqNumProcessed  bool
	DisablePersistMessages        bool
	DisableRequireOrigSendingTime bool
	CheckCompID                   bool
}

// NewFixEngineFromSettings constructs and wires a FixEngine from SessionSettings.
func NewFixEngineFromSettings(cfg SessionSettings) (*FixEngine, error) {
	var init *network.Initiator
	if cfg.ConnectAddr != "" {
		init = network.NewInitiator(cfg.ConnectAddr)
		if len(cfg.FailoverAddrs) > 0 {
			init.WithFailoverAddrs(cfg.FailoverAddrs...)
		}
		if cfg.SSLCertFile != "" || cfg.SSLCAFile != "" {
			tlsCfg, err := network.LoadTLSConfigWithOptions(network.TLSOptions{
				CertFile:   cfg.SSLCertFile,
				KeyFile:    cfg.SSLKeyFile,
				CAFile:     cfg.SSLCAFile,
				ServerName: cfg.SSLServerName,
				MinVersion: parseTLSMinVersion(cfg.SSLMinVersion),
			})
			if err != nil {
				return nil, fmt.Errorf("engine: load TLS: %w", err)
			}
			init.WithTLS(tlsCfg)
		}
	}

	st, err := openStoreFromSettings(cfg)
	if err != nil {
		return nil, err
	}

	eng := NewFixEngine(init)
	if cfg.BeginString != "" {
		eng.BeginString = cfg.BeginString
	}
	eng.DefaultApplVerID = cfg.DefaultApplVerID
	eng.SenderCompID = cfg.SenderCompID
	eng.TargetCompID = cfg.TargetCompID
	eng.SetEnforceSeqNum(cfg.EnforceSeqNum)
	eng.SetMaxSendingTimeDrift(cfg.MaxSendingTimeDrift)
	eng.ResendRequestChunkSize = cfg.ResendRequestChunkSize
	eng.EnableNextExpectedMsgSeqNum = cfg.EnableNextExpectedMsgSeqNum
	eng.EnableLastMsgSeqNumProcessed = cfg.EnableLastMsgSeqNumProcessed
	eng.DisablePersistMessages = cfg.DisablePersistMessages
	eng.DisableRequireOrigSendingTime = cfg.DisableRequireOrigSendingTime
	eng.CheckCompID = cfg.CheckCompID
	eng.SetupComponents(state.NewStateMachine(), st)
	if cfg.HeartbeatInterval > 0 {
		eng.heartbeatInterval = time.Duration(cfg.HeartbeatInterval) * time.Second
	}

	if err := applySpecsFromSettings(eng, cfg); err != nil {
		_ = st.Close()
		return nil, err
	}
	return eng, nil
}

func openStoreFromSettings(cfg SessionSettings) (store.Store, error) {
	switch cfg.StoreType {
	case "file":
		if cfg.StorePath == "" {
			return nil, fmt.Errorf("engine: file store requires StorePath")
		}
		fs := store.NewFileStore()
		if err := fs.Init(cfg.StorePath); err != nil {
			return nil, err
		}
		return fs, nil
	default:
		path := cfg.StorePath
		if path == "" {
			path = ":memory:"
		}
		st := store.NewSQLiteStore()
		if err := st.Init(path); err != nil {
			return nil, err
		}
		return st, nil
	}
}

func applySpecsFromSettings(eng *FixEngine, cfg SessionSettings) error {
	var transportSpec, appSpec *spec.FixSpec
	if cfg.SpecFile != "" {
		s, err := spec.Load(cfg.SpecFile)
		if err != nil {
			return fmt.Errorf("engine: load spec %q: %w", cfg.SpecFile, err)
		}
		transportSpec = s
	}
	if cfg.AppSpecFile != "" {
		s, err := spec.Load(cfg.AppSpecFile)
		if err != nil {
			return fmt.Errorf("engine: load app spec %q: %w", cfg.AppSpecFile, err)
		}
		appSpec = s
	}
	if transportSpec != nil && appSpec != nil {
		eng.SetSpecs(transportSpec, appSpec)
	} else if transportSpec != nil {
		eng.SetSpec(transportSpec)
	} else if appSpec != nil {
		eng.SetSpecs(nil, appSpec)
	}
	return nil
}

// NewMultiSessionEngineFromSettings constructs a MultiSessionEngine with optional TLS from SessionSettings.
func NewMultiSessionEngineFromSettings(addr string, cfg SessionSettings) (*MultiSessionEngine, error) {
	mse := NewMultiSessionEngine(addr)
	if cfg.SSLCertFile != "" || cfg.SSLCAFile != "" {
		tlsCfg, err := network.LoadTLSConfigWithOptions(network.TLSOptions{
			CertFile:   cfg.SSLCertFile,
			KeyFile:    cfg.SSLKeyFile,
			CAFile:     cfg.SSLCAFile,
			ServerName: cfg.SSLServerName,
			MinVersion: parseTLSMinVersion(cfg.SSLMinVersion),
		})
		if err != nil {
			return nil, fmt.Errorf("engine: load acceptor TLS: %w", err)
		}
		mse.WithTLS(tlsCfg)
	}
	mse.SetDefaultSettings(cfg)
	return mse, nil
}

func parseTLSMinVersion(v string) uint16 {
	if v == "1.3" {
		return tls.VersionTLS13
	}
	return tls.VersionTLS12
}
func (m *MultiSessionEngine) SetDefaultSettings(cfg SessionSettings) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.defaultSettings = &cfg
}

// RegisterSessionSettings registers per-session SessionSettings keyed by
// "BeginString:SenderCompID:TargetCompID".
func (m *MultiSessionEngine) RegisterSessionSettings(cfg SessionSettings) {
	key := fmt.Sprintf("%s:%s:%s", cfg.BeginString, cfg.SenderCompID, cfg.TargetCompID)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sessionSettings == nil {
		m.sessionSettings = make(map[string]SessionSettings)
	}
	m.sessionSettings[key] = cfg
}

func (m *MultiSessionEngine) applySettingsToEngine(eng *FixEngine, key string) {
	m.mu.RLock()
	def := m.defaultSettings
	per, hasPer := m.sessionSettings[key]
	m.mu.RUnlock()

	if def != nil {
		eng.SetEnforceSeqNum(def.EnforceSeqNum)
		eng.SetMaxSendingTimeDrift(def.MaxSendingTimeDrift)
		_ = applySpecsFromSettings(eng, *def)
	}
	if hasPer {
		eng.SetEnforceSeqNum(per.EnforceSeqNum)
		eng.SetMaxSendingTimeDrift(per.MaxSendingTimeDrift)
		_ = applySpecsFromSettings(eng, per)
	}
}
