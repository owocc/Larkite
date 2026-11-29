//go:build android

package components

func platformSizeConfigOverride() SizeConfig {
	return AndroidSizeConfig()
}
