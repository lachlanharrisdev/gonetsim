package tlscert

import (
	"crypto/x509"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func persistedConfig(dir string) Config {
	return Config{
		CertFile: filepath.Join(dir, PersistedCertFileName),
		KeyFile:  filepath.Join(dir, PersistedKeyFileName),
	}
}

func TestValidate(t *testing.T) {
	assert.NoError(t, Config{}.Validate())
	assert.NoError(t, Config{CertFile: "c", KeyFile: "k"}.Validate())
	assert.ErrorContains(t, Config{CertFile: "c"}.Validate(), "cert and key must be set together")
}

func TestTLSConfigEphemeral(t *testing.T) {
	c1, err := Config{}.TLSConfig()
	require.NoError(t, err)
	c2, err := Config{}.TLSConfig()
	require.NoError(t, err)

	leaf1, err := x509.ParseCertificate(c1.Certificates[0].Certificate[0])
	require.NoError(t, err)
	leaf2, err := x509.ParseCertificate(c2.Certificates[0].Certificate[0])
	require.NoError(t, err)
	assert.NotEqual(t, leaf1.SerialNumber, leaf2.SerialNumber, "each run gets a fresh cert")
	assert.Equal(t, []string{"localhost"}, leaf1.DNSNames)
}

func TestPersistedPair(t *testing.T) {
	dir := t.TempDir()
	conf := persistedConfig(dir)

	tlsConf, err := conf.TLSConfig()
	require.NoError(t, err)
	leaf, err := x509.ParseCertificate(tlsConf.Certificates[0].Certificate[0])
	require.NoError(t, err)
	firstSerial := leaf.SerialNumber

	for _, name := range []string{PersistedCertFileName, PersistedKeyFileName, PersistedCAFileName} {
		_, err := os.Stat(filepath.Join(dir, name))
		assert.NoError(t, err, name)
	}

	tlsConf, err = conf.TLSConfig()
	require.NoError(t, err)
	leaf, err = x509.ParseCertificate(tlsConf.Certificates[0].Certificate[0])
	require.NoError(t, err)
	assert.Equal(t, firstSerial, leaf.SerialNumber, "pair should be reused, not regenerated")

	caPEM, err := os.ReadFile(filepath.Join(dir, PersistedCAFileName))
	require.NoError(t, err)
	pool := x509.NewCertPool()
	require.True(t, pool.AppendCertsFromPEM(caPEM))
	_, err = leaf.Verify(x509.VerifyOptions{Roots: pool})
	assert.NoError(t, err)

	require.NoError(t, conf.Regenerate())
	tlsConf, err = conf.TLSConfig()
	require.NoError(t, err)
	leaf, err = x509.ParseCertificate(tlsConf.Certificates[0].Certificate[0])
	require.NoError(t, err)
	assert.NotEqual(t, firstSerial, leaf.SerialNumber, "pair should be regenerated")
}

func TestPersistedPairPartialFiles(t *testing.T) {
	dir := t.TempDir()
	conf := persistedConfig(dir)
	require.NoError(t, os.WriteFile(conf.CertFile, []byte("junk"), 0o644))
	_, err := conf.TLSConfig()
	assert.ErrorContains(t, err, "must exist together")
}

func TestExplicitPair(t *testing.T) {
	_, err := Config{CertFile: "/nope/cert.pem", KeyFile: "/nope/key.pem"}.TLSConfig()
	assert.ErrorContains(t, err, "not found")
}

func TestRegenerateRejectsExplicitPair(t *testing.T) {
	err := Config{CertFile: "c.pem", KeyFile: "k.pem"}.Regenerate()
	assert.ErrorContains(t, err, "regenerate only applies")
}

func TestCertExpiry(t *testing.T) {
	fresh, err := GenerateSelfSigned(SelfSignedOptions{ValidFor: time.Hour})
	require.NoError(t, err)
	assert.False(t, certExpired(fresh))

	expired, err := GenerateSelfSigned(SelfSignedOptions{ValidFor: -time.Hour})
	require.NoError(t, err)
	assert.True(t, certExpired(expired))
}

func TestDefaultSelfSignedOptions(t *testing.T) {
	assert.Equal(t, []string{"localhost"}, defaultSelfSignedOptions(SelfSignedOptions{}).DNSNames)
	assert.Equal(t, []string{"example.com"}, defaultSelfSignedOptions(SelfSignedOptions{DNSNames: []string{"example.com"}}).DNSNames)
}
