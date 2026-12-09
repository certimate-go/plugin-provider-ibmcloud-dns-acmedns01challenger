package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/certimate-go/certimate/pkg/core"
	upstream "github.com/go-acme/lego/v5/providers/dns/ibmcloud"
)

const (
	providerType = "ibmcloud-dns"
	accessType   = "ibmcloud-dns"
)

type accessConfig struct {
	Username setting `json:"username"`
	ApiKey   setting `json:"apiKey"`
}

func (c accessConfig) validate() error {
	if c.Username == "" {
		return fmt.Errorf("DNS access config requires %s", "username")
	}
	if c.ApiKey == "" {
		return fmt.Errorf("DNS access config requires %s", "apiKey")
	}
	return nil
}

type providerConfig struct {
	dnsSettings
	Timeout setting `json:"timeout"`
}

func newChallenger(access accessConfig, opts providerConfig) (core.ACMEChallenger, error) {
	if err := access.validate(); err != nil {
		return nil, err
	}
	values := map[string]string{
		"SOFTLAYER_USERNAME": string(access.Username),
		"SOFTLAYER_API_KEY":  string(access.ApiKey),
		"SOFTLAYER_TIMEOUT":  string(opts.Timeout),
	}
	if opts.TTL > 0 {
		values["SOFTLAYER_TTL"] = strconv.Itoa(opts.TTL)
	}
	restore, err := withEnvironment(values)
	if err != nil {
		return nil, err
	}
	defer restore()
	return upstream.NewDNSProvider()
}

func (*server) RuntimeConfig(context.Context) (json.RawMessage, error) {
	defaults := upstream.NewDefaultConfig()
	return json.Marshal(map[string]any{
		"propagation_timeout_seconds":          defaults.PropagationTimeout / time.Second,
		"propagation_polling_interval_seconds": defaults.PollingInterval / time.Second,
		"sequential":                           false,
		"sequence_interval_seconds":            0,
	})
}
