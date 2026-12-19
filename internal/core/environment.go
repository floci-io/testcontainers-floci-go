package core

import "maps"

var environmentAliases = map[string]string{
	"FLOCI_DOCKER_NETWORK":          "FLOCI_SERVICES_DOCKER_NETWORK",
	"FLOCI_AZ_DOCKER_NETWORK":       "FLOCI_AZ_SERVICES_DOCKER_NETWORK",
	"FLOCI_GCP_DOCKER_NETWORK":      "FLOCI_GCP_SERVICES_DOCKER_NETWORK",
	"FLOCI_OCI_DOCKER_NETWORK":      "FLOCI_OCI_SERVICES_DOCKER_NETWORK",
	"FLOCI_DOCKER_HOST_OVERRIDE":    "FLOCI_SERVICES_LAMBDA_DOCKER_HOST_OVERRIDE",
	"FLOCI_AZ_DOCKER_HOST_OVERRIDE": "FLOCI_AZ_SERVICES_FUNCTIONS_DOCKER_HOST_OVERRIDE",
	"FLOCI_TLS_HTTPS_PORT":          "FLOCI_TLS_AWS_HTTPS_PORT",
}

// legacyDefaults leaves canonical names unset until callers have supplied their options.
// An explicit canonical value remains identifiable even when it equals a generated default.
// Legacy defaults stay visible to customizers, as they were before canonical emission.
func legacyDefaults(env map[string]string) map[string]string {
	result := CompatibleEnvironment(env)
	for canonical := range environmentAliases {
		delete(result, canonical)
	}
	return result
}

// CompatibleEnvironment expands shared identity aliases. A canonical value wins when both
// names are present. Apply this after caller options have overridden legacy defaults.
func CompatibleEnvironment(env map[string]string) map[string]string {
	result := maps.Clone(env)
	if result == nil {
		result = map[string]string{}
	}
	for canonical, legacy := range environmentAliases {
		value, present := env[canonical]
		if !present {
			value, present = env[legacy]
		}
		if present {
			result[canonical], result[legacy] = value, value
		}
	}
	return result
}
