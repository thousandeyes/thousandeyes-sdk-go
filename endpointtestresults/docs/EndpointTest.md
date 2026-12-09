# EndpointTest

## Composed model

`EndpointTest` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[EndpointAgentToServerTest](EndpointAgentToServerTest.md) | `EndpointAgentToServerTest`
[EndpointHttpServerTest](EndpointHttpServerTest.md) | `EndpointHttpServerTest`

The `type` property determines which type is used.

## Methods

### EndpointAgentToServerTestAsEndpointTest

`func EndpointAgentToServerTestAsEndpointTest(v *EndpointAgentToServerTest) EndpointTest`

EndpointAgentToServerTestAsEndpointTest wraps a EndpointAgentToServerTest in EndpointTest.

### EndpointHttpServerTestAsEndpointTest

`func EndpointHttpServerTestAsEndpointTest(v *EndpointHttpServerTest) EndpointTest`

EndpointHttpServerTestAsEndpointTest wraps a EndpointHttpServerTest in EndpointTest.

### GetActualInstance

`func (obj *EndpointTest) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


