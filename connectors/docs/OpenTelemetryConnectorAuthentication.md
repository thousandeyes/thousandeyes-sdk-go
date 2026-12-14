# OpenTelemetryConnectorAuthentication

## Composed model

`OpenTelemetryConnectorAuthentication` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[BasicAuthentication](BasicAuthentication.md) | `BasicAuthentication`
[BearerTokenAuthentication](BearerTokenAuthentication.md) | `BearerTokenAuthentication`
[OauthClientCredentialsAuthentication](OauthClientCredentialsAuthentication.md) | `OauthClientCredentialsAuthentication`

The `type` property determines which type is used.

## Methods

### BasicAuthenticationAsOpenTelemetryConnectorAuthentication

`func BasicAuthenticationAsOpenTelemetryConnectorAuthentication(v *BasicAuthentication) OpenTelemetryConnectorAuthentication`

BasicAuthenticationAsOpenTelemetryConnectorAuthentication wraps a BasicAuthentication in OpenTelemetryConnectorAuthentication.

### BearerTokenAuthenticationAsOpenTelemetryConnectorAuthentication

`func BearerTokenAuthenticationAsOpenTelemetryConnectorAuthentication(v *BearerTokenAuthentication) OpenTelemetryConnectorAuthentication`

BearerTokenAuthenticationAsOpenTelemetryConnectorAuthentication wraps a BearerTokenAuthentication in OpenTelemetryConnectorAuthentication.

### OauthClientCredentialsAuthenticationAsOpenTelemetryConnectorAuthentication

`func OauthClientCredentialsAuthenticationAsOpenTelemetryConnectorAuthentication(v *OauthClientCredentialsAuthentication) OpenTelemetryConnectorAuthentication`

OauthClientCredentialsAuthenticationAsOpenTelemetryConnectorAuthentication wraps a OauthClientCredentialsAuthentication in OpenTelemetryConnectorAuthentication.

### GetActualInstance

`func (obj *OpenTelemetryConnectorAuthentication) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
