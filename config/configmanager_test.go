package config_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/config"
	"github.com/wxcuop/gofixmsg/crypt"
)

func TestManager_LoadAndGet(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "test.ini")
	content := `
heartbeat_interval = 15
sender_comp_id = CL

[session]
target_comp_id = SV
`
	require.NoError(t, os.WriteFile(cfgPath, []byte(content), 0600))

	mgr := &config.Manager{}
	require.Equal(t, "", mgr.Get("", "heartbeat_interval"))
	require.NoError(t, mgr.Load(cfgPath))

	require.Equal(t, "15", mgr.Get("", "heartbeat_interval"))
	require.Equal(t, "CL", mgr.Get("", "sender_comp_id"))
	require.Equal(t, "SV", mgr.Get("session", "target_comp_id"))
	require.Equal(t, "", mgr.Get("session", "missing"))
	require.Error(t, mgr.Load(filepath.Join(dir, "nonexistent.ini")))
}

func TestManager_MustLoadPanics(t *testing.T) {
	mgr := &config.Manager{}
	require.Panics(t, func() {
		mgr.MustLoad(filepath.Join(t.TempDir(), "missing.ini"))
	})
}

func TestManager_GetDecrypted(t *testing.T) {
	pass := "secret-passphrase"
	enc, err := crypt.EncryptString("s3cr3t-token", pass)
	require.NoError(t, err)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "enc.ini")
	content := "plain = hello\n" +
		"secret = ENC:" + enc + "\n" +
		"corrupt = ENC:not-valid-base64!!!\n"
	require.NoError(t, os.WriteFile(cfgPath, []byte(content), 0600))

	mgr := &config.Manager{}
	require.NoError(t, mgr.Load(cfgPath))

	v, err := mgr.GetDecrypted("", "plain", "")
	require.NoError(t, err)
	require.Equal(t, "hello", v)

	v, err = mgr.GetDecrypted("", "missing", pass)
	require.NoError(t, err)
	require.Equal(t, "", v)

	_, err = mgr.GetDecrypted("", "secret", "")
	require.Error(t, err)

	v, err = mgr.GetDecrypted("", "secret", pass)
	require.NoError(t, err)
	require.Equal(t, "s3cr3t-token", v)

	_, err = mgr.GetDecrypted("", "corrupt", pass)
	require.Error(t, err)
}

func TestGetManager_SingletonAndConcurrentAccess(t *testing.T) {
	m1 := config.GetManager()
	m2 := config.GetManager()
	require.Same(t, m1, m2)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "concurrent.ini")
	require.NoError(t, os.WriteFile(cfgPath, []byte("k = v\n"), 0600))

	mgr := &config.Manager{}
	require.NoError(t, mgr.Load(cfgPath))

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				_ = mgr.Load(cfgPath)
			} else {
				_ = mgr.Get("", "k")
			}
		}(i)
	}
	wg.Wait()
}
