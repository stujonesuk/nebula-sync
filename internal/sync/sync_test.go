package sync

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lovelaze/nebula-sync/internal/config"
	piholemock "github.com/lovelaze/nebula-sync/internal/mocks/pihole"
	"github.com/lovelaze/nebula-sync/internal/pihole"
	"github.com/lovelaze/nebula-sync/internal/pihole/model"
	"github.com/lovelaze/nebula-sync/internal/sync/retry"
)

func Test_target_authenticate(t *testing.T) {
	primary := piholemock.NewClient(t)
	replica := piholemock.NewClient(t)

	mockClient := &config.Client{
		SkipTLSVerification: false,
		RetryDelay:          1,
	}

	target := target{
		Primary:  primary,
		Replicas: []pihole.Client{replica},
		Client:   mockClient,
	}

	primary.EXPECT().PostAuth().Once().Return(nil)
	replica.EXPECT().PostAuth().Once().Return(nil)

	err := target.authenticate()
	assert.NoError(t, err)
}

func Test_target_deleteSessions(t *testing.T) {
	primary := piholemock.NewClient(t)
	replica := piholemock.NewClient(t)

	mockClient := &config.Client{
		SkipTLSVerification: false,
		RetryDelay:          1,
	}

	target := target{
		Primary:  primary,
		Replicas: []pihole.Client{replica},
		Client:   mockClient,
	}

	primary.EXPECT().DeleteSession().Once().Return(nil)
	replica.EXPECT().DeleteSession().Once().Return(nil)

	target.deleteSessions()
}

func Test_target_deleteSessions_retriesPrimaryAndReplicas(t *testing.T) {
	retry.Init(&config.Client{RetryDelay: 0})
	primary := piholemock.NewClient(t)
	replica := piholemock.NewClient(t)
	primary.EXPECT().DeleteSession().Once().Return(errors.New("temporarily unavailable"))
	primary.EXPECT().DeleteSession().Once().Return(nil)
	replica.EXPECT().DeleteSession().Once().Return(errors.New("temporarily unavailable"))
	replica.EXPECT().DeleteSession().Once().Return(nil)

	target := target{Primary: primary, Replicas: []pihole.Client{replica}}
	target.deleteSessions()
}

func TestPrimaryRetries(t *testing.T) {
	retry.Init(&config.Client{RetryDelay: 0})
	primary := piholemock.NewClient(t)
	target := target{Primary: primary}
	temporary := errors.New("temporary")
	primary.EXPECT().PostAuth().Once().Return(temporary)
	primary.EXPECT().PostAuth().Once().Return(nil)
	require.NoError(t, target.authenticate())

	primary.EXPECT().GetTeleporter().Once().Return(nil, temporary)
	primary.EXPECT().GetTeleporter().Once().Return([]byte("archive"), nil)
	require.NoError(t, target.syncTeleporters(nil))

	primary.EXPECT().GetConfig().Once().Return(nil, temporary)
	primary.EXPECT().GetConfig().Once().Return(emptyConfigResponse(), nil)
	settings := &config.ConfigSettings{
		DNS: &config.ConfigSetting{}, DHCP: &config.ConfigSetting{}, NTP: &config.ConfigSetting{},
		Resolver: &config.ConfigSetting{}, Database: &config.ConfigSetting{}, Misc: &config.ConfigSetting{},
		Debug: &config.ConfigSetting{},
	}
	assert.NoError(t, target.syncConfigs(settings))
}

func TestPrimaryRetryExhaustion(t *testing.T) {
	retry.Init(&config.Client{RetryDelay: 0})
	failure := errors.New("primary unavailable")
	primary := piholemock.NewClient(t)
	target := target{Primary: primary}
	primary.EXPECT().PostAuth().Times(retry.AttemptsPostAuth).Return(failure)
	require.ErrorIs(t, target.authenticate(), failure)
	primary.EXPECT().GetTeleporter().Times(retry.AttemptsGetTeleporter).Return(nil, failure)
	require.ErrorIs(t, target.syncTeleporters(nil), failure)
	primary.EXPECT().GetConfig().Times(retry.AttemptsGetConfig).Return(nil, failure)
	require.ErrorIs(t, target.syncConfigs(nil), failure)
}

func TestReplicaTeleporterFailurePropagates(t *testing.T) {
	retry.Init(&config.Client{RetryDelay: 0})
	failure := errors.New("replica unavailable")
	primary := piholemock.NewClient(t)
	replica := piholemock.NewClient(t)
	primary.EXPECT().GetTeleporter().Once().Return([]byte("archive"), nil)
	replica.EXPECT().PostTeleporter([]byte("archive"), (*model.PostTeleporterRequest)(nil)).
		Times(retry.AttemptsPostTeleporter).Return(failure)
	target := target{Primary: primary, Replicas: []pihole.Client{replica}}
	require.ErrorIs(t, target.syncTeleporters(nil), failure)
}

func Test_target_syncTeleporters(t *testing.T) {
	primary := piholemock.NewClient(t)
	replica := piholemock.NewClient(t)

	mockClient := &config.Client{
		SkipTLSVerification: false,
		RetryDelay:          1,
	}

	target := target{
		Primary:  primary,
		Replicas: []pihole.Client{replica},
		Client:   mockClient,
	}

	gravitySettings := config.GravitySettings{
		DHCPLeases:        false,
		Group:             false,
		Adlist:            false,
		AdlistByGroup:     false,
		Domainlist:        false,
		DomainlistByGroup: false,
		Client:            false,
		ClientByGroup:     false,
	}

	primary.EXPECT().GetTeleporter().Once().Return([]byte{}, nil)
	replica.EXPECT().PostTeleporter([]byte{}, createPostTeleporterRequest(&gravitySettings)).Once().Return(nil)

	err := target.syncTeleporters(&gravitySettings)
	assert.NoError(t, err)
}

func Test_target_syncConfigs(t *testing.T) {
	primary := piholemock.NewClient(t)
	replica := piholemock.NewClient(t)

	mockClient := &config.Client{
		SkipTLSVerification: false,
		RetryDelay:          1,
	}

	target := target{
		Primary:  primary,
		Replicas: []pihole.Client{replica},
		Client:   mockClient,
	}

	configResponse := emptyConfigResponse()

	gravitySettings := config.ConfigSettings{
		DNS:       config.NewConfigSetting(false, nil, nil),
		DHCP:      config.NewConfigSetting(false, nil, nil),
		NTP:       config.NewConfigSetting(false, nil, nil),
		Resolver:  config.NewConfigSetting(false, nil, nil),
		Database:  config.NewConfigSetting(false, nil, nil),
		Webserver: config.NewConfigSetting(false, nil, nil),
		Files:     config.NewConfigSetting(false, nil, nil),
		Misc:      config.NewConfigSetting(false, nil, nil),
		Debug:     config.NewConfigSetting(false, nil, nil),
	}

	primary.EXPECT().GetConfig().Once().Return(configResponse, nil)
	replica.EXPECT().PatchConfig(createPatchConfigRequest(&gravitySettings, configResponse)).Once().Return(nil)

	err := target.syncConfigs(&gravitySettings)
	assert.NoError(t, err)
}

func Test_target_runGravity(t *testing.T) {
	primary := piholemock.NewClient(t)
	replica := piholemock.NewClient(t)

	mockClient := &config.Client{
		SkipTLSVerification: false,
		RetryDelay:          1,
	}

	target := target{
		Primary:  primary,
		Replicas: []pihole.Client{replica},
		Client:   mockClient,
	}

	replica.EXPECT().PostRunGravity().Once().Return(nil)

	err := target.runGravity()
	assert.NoError(t, err)
}

func Test_filterPatchConfigRequest_enabled(t *testing.T) {
	dns := emptyConfigResponse().Get("dns")

	request := filterPatchConfigRequest(&config.ConfigSetting{
		Enabled: true,
		Filter:  nil,
	}, dns)
	assert.Equal(t, dns, request)
}

func Test_filterPatchConfigRequest_disabled(t *testing.T) {
	dns := emptyConfigResponse().Get("dns")

	request := filterPatchConfigRequest(&config.ConfigSetting{
		Enabled: false,
		Filter:  nil,
	}, dns)
	assert.Nil(t, request)
}

func emptyConfigResponse() *model.ConfigResponse {
	return &model.ConfigResponse{Config: map[string]any{
		"dns":      map[string]any{},
		"dhcp":     map[string]any{},
		"ntp":      map[string]any{},
		"resolver": map[string]any{},
		"database": map[string]any{},
		"misc":     map[string]any{},
		"debug":    map[string]any{},
	}}
}
