package onepassword

import (
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

type onepasswordConfig struct {
	Token             *string `hcl:"token"`
	URL               *string `hcl:"url"`
	UsersClientID     *string `hcl:"users_client_id"`
	UsersClientSecret *string `hcl:"users_client_secret"`
	UsersAccountID    *string `hcl:"users_account_id"`
	UsersAPIURL       *string `hcl:"users_api_url"`
}

func ConfigInstance() interface{} {
	return &onepasswordConfig{}
}

// GetConfig :: retrieve and cast connection config from query data
func GetConfig(connection *plugin.Connection) onepasswordConfig {
	if connection == nil || connection.GetConfig() == nil {
		return onepasswordConfig{}
	}
	config, _ := connection.GetConfig().(onepasswordConfig)
	return config
}
