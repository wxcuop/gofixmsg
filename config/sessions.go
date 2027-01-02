package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/ini.v1"
)

// SessionConfig holds parsed QuickFIX-style [DEFAULT] + [SESSION] configuration.
type SessionConfig struct {
	ConnectionType                string
	BeginString                   string
	DefaultApplVerID              string
	SenderCompID                  string
	TargetCompID                  string
	ListenAddr                    string
	ConnectAddr                   string
	FailoverAddrs                 []string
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

// LoadSessions reads a QuickFIX-style INI file at path and returns one SessionConfig per [SESSION].
func LoadSessions(path string) ([]SessionConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return LoadSessionsBytes(data)
}

// LoadSessionsBytes parses QuickFIX-style INI bytes and returns one SessionConfig per [SESSION].
func LoadSessionsBytes(data []byte) ([]SessionConfig, error) {
	f, err := ini.LoadSources(ini.LoadOptions{AllowNonUniqueSections: true}, data)
	if err != nil {
		return nil, err
	}

	defaults := map[string]string{}
	for _, sec := range f.Sections() {
		name := sec.Name()
		if name == ini.DefaultSection || name == "DEFAULT" || name == "" {
			for _, k := range sec.Keys() {
				defaults[k.Name()] = k.String()
			}
		}
	}

	sections, _ := f.SectionsByName("SESSION")
	if len(sections) == 0 {
		for _, sec := range f.Sections() {
			name := sec.Name()
			if name == ini.DefaultSection || name == "DEFAULT" {
				continue
			}
			sections = append(sections, sec)
		}
	}
	if len(sections) == 0 {
		return nil, fmt.Errorf("config: no [SESSION] sections found")
	}

	out := make([]SessionConfig, 0, len(sections))
	for i, sec := range sections {
		secMap := make(map[string]string, len(sec.Keys()))
		for _, k := range sec.Keys() {
			secMap[k.Name()] = k.String()
		}
		cfg, err := parseSessionMap(secMap, defaults)
		if err != nil {
			return nil, fmt.Errorf("config: session %d: %w", i+1, err)
		}
		out = append(out, cfg)
	}
	return out, nil
}

func parseSessionMap(sec, def map[string]string) (SessionConfig, error) {
	get := func(keys ...string) string {
		if v := firstVal(sec, keys...); v != "" {
			return v
		}
		return firstVal(def, keys...)
	}
	cfg := SessionConfig{
		ConnectionType:   strings.ToLower(get("ConnectionType", "connection_type")),
		BeginString:      get("BeginString", "begin_string"),
		DefaultApplVerID: get("DefaultApplVerID", "default_appl_ver_id"),
		SenderCompID:     get("SenderCompID", "sender_comp_id"),
		TargetCompID:     get("TargetCompID", "target_comp_id"),
		ListenAddr:       get("listen_addr"),
		ConnectAddr:      get("connect_addr"),
		StoreType:        strings.ToLower(get("store_type")),
		StorePath:        get("store_path", "FileStorePath", "SQLiteStorePath"),
		SpecFile:         get("spec_file", "DataDictionary", "TransportDataDictionary"),
		AppSpecFile:      get("app_spec_file", "AppDataDictionary"),
		SSLCertFile:      get("ssl_cert_file", "SocketCertFile"),
		SSLKeyFile:       get("ssl_key_file", "SocketKeyFile"),
		SSLCAFile:        get("ssl_ca_file", "SocketCAFile"),
		SSLServerName:    get("ssl_server_name", "SocketServerName"),
		SSLMinVersion:    get("ssl_min_version"),
	}
	if fa := get("failover_addrs"); fa != "" {
		for _, part := range strings.Split(fa, ",") {
			if p := strings.TrimSpace(part); p != "" {
				cfg.FailoverAddrs = append(cfg.FailoverAddrs, p)
			}
		}
	}
	for _, idx := range []string{"1", "2", "3"} {
		if port := get("SocketConnectPort" + idx); port != "" {
			host := get("SocketConnectHost" + idx)
			if host == "" {
				host = "127.0.0.1"
			}
			cfg.FailoverAddrs = append(cfg.FailoverAddrs, host+":"+port)
		}
	}

	if cfg.ListenAddr == "" {
		if port := get("SocketAcceptPort"); port != "" {
			host := get("SocketAcceptHost")
			if host == "" {
				host = "0.0.0.0"
			}
			cfg.ListenAddr = host + ":" + port
		}
	}
	if cfg.ConnectAddr == "" {
		if port := get("SocketConnectPort"); port != "" {
			host := get("SocketConnectHost")
			if host == "" {
				host = "127.0.0.1"
			}
			cfg.ConnectAddr = host + ":" + port
		}
	}

	if cfg.StoreType == "" && get("FileStorePath") != "" {
		cfg.StoreType = "file"
	}

	cfg.HeartbeatInterval = 30
	if hbStr := get("HeartBtInt", "heartbeat_interval"); hbStr != "" {
		n, err := strconv.Atoi(hbStr)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("invalid HeartBtInt %q", hbStr)
		}
		cfg.HeartbeatInterval = n
	}

	if seqStr := get("ValidateSequenceNumbers", "enforce_seq_num"); seqStr != "" {
		b, err := parseBool(seqStr)
		if err != nil {
			return cfg, fmt.Errorf("invalid ValidateSequenceNumbers %q", seqStr)
		}
		cfg.EnforceSeqNum = b
	}

	if latStr := get("MaxLatency", "max_sending_time_drift"); latStr != "" {
		if d, err := time.ParseDuration(latStr); err == nil {
			cfg.MaxSendingTimeDrift = d
		} else if secs, serr := strconv.Atoi(latStr); serr == nil && secs >= 0 {
			cfg.MaxSendingTimeDrift = time.Duration(secs) * time.Second
		} else {
			return cfg, fmt.Errorf("invalid MaxLatency %q", latStr)
		}
	}

	parseCompatKnobs(&cfg, get)

	if cfg.BeginString == "" {
		return cfg, fmt.Errorf("missing BeginString")
	}
	if cfg.SenderCompID == "" {
		return cfg, fmt.Errorf("missing SenderCompID")
	}
	if cfg.TargetCompID == "" {
		return cfg, fmt.Errorf("missing TargetCompID")
	}
	return cfg, nil
}

func parseCompatKnobs(cfg *SessionConfig, get func(...string) string) {
	if v := get("ResendRequestChunkSize", "resend_request_chunk_size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.ResendRequestChunkSize = n
		}
	}
	if v := get("EnableNextExpectedMsgSeqNum", "enable_next_expected_msg_seq_num"); v != "" {
		if b, err := parseBool(v); err == nil {
			cfg.EnableNextExpectedMsgSeqNum = b
		}
	}
	if v := get("EnableLastMsgSeqNumProcessed", "enable_last_msg_seq_num_processed"); v != "" {
		if b, err := parseBool(v); err == nil {
			cfg.EnableLastMsgSeqNumProcessed = b
		}
	}
	if v := get("PersistMessages", "persist_messages"); v != "" {
		if b, err := parseBool(v); err == nil {
			cfg.DisablePersistMessages = !b
		}
	}
	if v := get("RequiresOrigSendingTime", "requires_orig_sending_time"); v != "" {
		if b, err := parseBool(v); err == nil {
			cfg.DisableRequireOrigSendingTime = !b
		}
	}
	if v := get("CheckCompID", "check_comp_id"); v != "" {
		if b, err := parseBool(v); err == nil {
			cfg.CheckCompID = b
		}
	}
}

func firstVal(m map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(m[k]); v != "" {
			return v
		}
	}
	return ""
}

func parseBool(v string) (bool, error) {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "Y", "YES", "TRUE", "1":
		return true, nil
	case "N", "NO", "FALSE", "0":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean %q", v)
	}
}
