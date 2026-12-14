# PanoramaConnectorAuth

## Composed model

`PanoramaConnectorAuth` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[PanoramaTokenAuthentication](PanoramaTokenAuthentication.md) | `PanoramaTokenAuthentication`
[PanoramaKeyGenAuthentication](PanoramaKeyGenAuthentication.md) | `PanoramaKeyGenAuthentication`

The `type` property determines which type is used.

## Methods

### PanoramaTokenAuthenticationAsPanoramaConnectorAuth

`func PanoramaTokenAuthenticationAsPanoramaConnectorAuth(v *PanoramaTokenAuthentication) PanoramaConnectorAuth`

PanoramaTokenAuthenticationAsPanoramaConnectorAuth wraps a PanoramaTokenAuthentication in PanoramaConnectorAuth.

### PanoramaKeyGenAuthenticationAsPanoramaConnectorAuth

`func PanoramaKeyGenAuthenticationAsPanoramaConnectorAuth(v *PanoramaKeyGenAuthentication) PanoramaConnectorAuth`

PanoramaKeyGenAuthenticationAsPanoramaConnectorAuth wraps a PanoramaKeyGenAuthentication in PanoramaConnectorAuth.

### GetActualInstance

`func (obj *PanoramaConnectorAuth) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


