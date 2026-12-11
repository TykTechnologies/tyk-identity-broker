package initializer

import (
	"github.com/TykTechnologies/storage/persistent"
	temporal "github.com/TykTechnologies/storage/temporal/keyvalue"
	"github.com/TykTechnologies/tyk-identity-broker/backends"

	logger "github.com/TykTechnologies/tyk-identity-broker/log"
	"github.com/TykTechnologies/tyk-identity-broker/providers"
	"github.com/TykTechnologies/tyk-identity-broker/tap"
	"github.com/TykTechnologies/tyk-identity-broker/tothic"
	"github.com/TykTechnologies/tyk/certs"
	"github.com/sirupsen/logrus"
)

var log = logger.Get()
var initializerLogger = log.WithField("prefix", "TIB INITIALIZER")

// initBackend: Get our backend to use from configs files, new back-ends must be registered here
func InitBackend(profileBackendConfiguration interface{}, identityBackendConfiguration interface{}) (tap.AuthRegisterBackend, tap.AuthRegisterBackend) {

	AuthConfigStore := &backends.InMemoryBackend{}
	IdentityKeyStore := &backends.RedisBackend{KeyPrefix: "identity-cache."}

	initializerLogger.Info("Initialising Profile Configuration Store")
	AuthConfigStore.Init(profileBackendConfiguration)
	initializerLogger.Info("Initialising Identity Cache")
	IdentityKeyStore.Init(identityBackendConfiguration)

	return AuthConfigStore, IdentityKeyStore
}

// CreateBackendFromRedisConn: creates a redis backend from an existent redis Connection
func CreateBackendFromRedisConn(kv temporal.KeyValue, keyPrefix string) tap.AuthRegisterBackend {
	redisBackend := &backends.RedisBackend{KeyPrefix: keyPrefix}

	initializerLogger.Info("Initializing Identity Cache")
	redisBackend.SetDb(kv)

	return redisBackend
}

func SetLogger(newLogger *logrus.Logger) {
	logger.SetLogger(newLogger)
	log = newLogger

	initializerLogger = &logrus.Entry{Logger: log}
	initializerLogger = initializerLogger.Logger.WithField("prefix", "TIB INITIALIZER")
}

func SetCertManager(cm certs.CertificateManager) {
	providers.CertManager = cm
}

// SetTLSCipherSuites sets the TLS 1.0-1.2 cipher suites the providers offer on the
// TLS connections they open with their own TLS config (LDAPS). An empty list keeps
// Go's default list. See providers.SetTLSCipherSuites.
func SetTLSCipherSuites(suites []uint16) {
	providers.SetTLSCipherSuites(suites)
}

func CreateInMemoryBackend() tap.AuthRegisterBackend {
	inMemoryBackend := &backends.InMemoryBackend{}
	var config interface{}
	inMemoryBackend.Init(config)
	return inMemoryBackend
}

func CreateMongoBackend(store persistent.PersistentStorage) tap.AuthRegisterBackend {
	mongoBackend := &backends.MongoBackend{
		Store:      store,
		Collection: tap.ProfilesCollectionName,
	}
	var config interface{}
	mongoBackend.Init(config)
	return mongoBackend
}

func SetConfigHandler(backend tap.AuthRegisterBackend) {
	tothic.SetParamsStoreHandler(backend)
}
