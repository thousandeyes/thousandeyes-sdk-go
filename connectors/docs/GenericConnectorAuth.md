# GenericConnectorAuth

## Composed model

`GenericConnectorAuth` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[BasicAuthentication](BasicAuthentication.md) | `BasicAuthentication`
[BearerTokenAuthentication](BearerTokenAuthentication.md) | `BearerTokenAuthentication`
[OtherTokenAuthentication](OtherTokenAuthentication.md) | `OtherTokenAuthentication`
[OauthCodeAuthentication](OauthCodeAuthentication.md) | `OauthCodeAuthentication`
[OauthClientCredentialsAuthentication](OauthClientCredentialsAuthentication.md) | `OauthClientCredentialsAuthentication`

The `type` property determines which type is used.

## Methods

### BasicAuthenticationAsGenericConnectorAuth

`func BasicAuthenticationAsGenericConnectorAuth(v *BasicAuthentication) GenericConnectorAuth`

BasicAuthenticationAsGenericConnectorAuth wraps a BasicAuthentication in GenericConnectorAuth.

### BearerTokenAuthenticationAsGenericConnectorAuth

`func BearerTokenAuthenticationAsGenericConnectorAuth(v *BearerTokenAuthentication) GenericConnectorAuth`

BearerTokenAuthenticationAsGenericConnectorAuth wraps a BearerTokenAuthentication in GenericConnectorAuth.

### OtherTokenAuthenticationAsGenericConnectorAuth

`func OtherTokenAuthenticationAsGenericConnectorAuth(v *OtherTokenAuthentication) GenericConnectorAuth`

OtherTokenAuthenticationAsGenericConnectorAuth wraps a OtherTokenAuthentication in GenericConnectorAuth.

### OauthCodeAuthenticationAsGenericConnectorAuth

`func OauthCodeAuthenticationAsGenericConnectorAuth(v *OauthCodeAuthentication) GenericConnectorAuth`

OauthCodeAuthenticationAsGenericConnectorAuth wraps a OauthCodeAuthentication in GenericConnectorAuth.

### OauthClientCredentialsAuthenticationAsGenericConnectorAuth

`func OauthClientCredentialsAuthenticationAsGenericConnectorAuth(v *OauthClientCredentialsAuthentication) GenericConnectorAuth`

OauthClientCredentialsAuthenticationAsGenericConnectorAuth wraps a OauthClientCredentialsAuthentication in GenericConnectorAuth.

### GetActualInstance

`func (obj *GenericConnectorAuth) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


