package integration

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
)

func generateMTLSCerts(t *testing.T, dir string) (caFile, srvCert, srvKey, cliCert, cliKey string) {
	t.Helper()
	caKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "TestCA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	require.NoError(t, err)
	caCert, err := x509.ParseCertificate(caDER)
	require.NoError(t, err)

	caFile = filepath.Join(dir, "ca.pem")
	require.NoError(t, os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0600))

	signLeaf := func(name string, serial int64) (string, string) {
		k, gerr := rsa.GenerateKey(rand.Reader, 2048)
		require.NoError(t, gerr)
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(serial),
			Subject:      pkix.Name{CommonName: name},
			NotBefore:    time.Now().Add(-time.Hour),
			NotAfter:     time.Now().Add(time.Hour),
			KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
			ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
			IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
			DNSNames:     []string{"localhost"},
		}
		der, cerr := x509.CreateCertificate(rand.Reader, tmpl, caCert, &k.PublicKey, caKey)
		require.NoError(t, cerr)
		cPath := filepath.Join(dir, name+".crt")
		kPath := filepath.Join(dir, name+".key")
		require.NoError(t, os.WriteFile(cPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600))
		require.NoError(t, os.WriteFile(kPath, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}), 0600))
		return cPath, kPath
	}

	srvCert, srvKey = signLeaf("server", 2)
	cliCert, cliKey = signLeaf("client", 3)
	return caFile, srvCert, srvKey, cliCert, cliKey
}

func TestFIXOverMTLS_EndToEnd(t *testing.T) {
	dir := t.TempDir()
	caFile, srvCert, srvKey, cliCert, cliKey := generateMTLSCerts(t, dir)

	mse, err := engine.NewMultiSessionEngineFromSettings("127.0.0.1:0", engine.SessionSettings{
		SSLCertFile: srvCert,
		SSLKeyFile:  srvKey,
		SSLCAFile:   caFile,
	})
	require.NoError(t, err)
	require.NoError(t, mse.Start())
	defer mse.Stop()

	initEng, err := engine.NewFixEngineFromSettings(engine.SessionSettings{
		BeginString:  "FIX.4.4",
		SenderCompID: "CL_TLS",
		TargetCompID: "SV_TLS",
		ConnectAddr:  mse.Acceptor.AddrString(),
		SSLCertFile:  cliCert,
		SSLKeyFile:   cliKey,
		SSLCAFile:    caFile,
	})
	require.NoError(t, err)
	defer initEng.Store.Close()
	defer initEng.Close()

	require.NoError(t, initEng.Connect())
	require.NoError(t, initEng.SendMessage(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:    "A",
		fixmsg.TagHeartBtInt: "30",
	})))

	require.Eventually(t, func() bool {
		_, ok := mse.GetSession("FIX.4.4:SV_TLS:CL_TLS")
		return ok
	}, 2*time.Second, 20*time.Millisecond)
}
