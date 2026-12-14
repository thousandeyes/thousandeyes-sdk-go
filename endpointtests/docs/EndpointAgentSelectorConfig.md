# EndpointAgentSelectorConfig

## Composed model

`EndpointAgentSelectorConfig` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[EndpointAllAgentsSelectorConfig](EndpointAllAgentsSelectorConfig.md) | `EndpointAllAgentsSelectorConfig`
[EndpointSpecificAgentsSelectorConfig](EndpointSpecificAgentsSelectorConfig.md) | `EndpointSpecificAgentsSelectorConfig`
[EndpointAgentLabelsSelectorConfig](EndpointAgentLabelsSelectorConfig.md) | `EndpointAgentLabelsSelectorConfig`
[EndpointAgentTagsSelectorConfig](EndpointAgentTagsSelectorConfig.md) | `EndpointAgentTagsSelectorConfig`

The `agentSelectorType` property determines which type is used.

## Methods

### EndpointAllAgentsSelectorConfigAsEndpointAgentSelectorConfig

`func EndpointAllAgentsSelectorConfigAsEndpointAgentSelectorConfig(v *EndpointAllAgentsSelectorConfig) EndpointAgentSelectorConfig`

EndpointAllAgentsSelectorConfigAsEndpointAgentSelectorConfig wraps a EndpointAllAgentsSelectorConfig in EndpointAgentSelectorConfig.

### EndpointSpecificAgentsSelectorConfigAsEndpointAgentSelectorConfig

`func EndpointSpecificAgentsSelectorConfigAsEndpointAgentSelectorConfig(v *EndpointSpecificAgentsSelectorConfig) EndpointAgentSelectorConfig`

EndpointSpecificAgentsSelectorConfigAsEndpointAgentSelectorConfig wraps a EndpointSpecificAgentsSelectorConfig in EndpointAgentSelectorConfig.

### EndpointAgentLabelsSelectorConfigAsEndpointAgentSelectorConfig

`func EndpointAgentLabelsSelectorConfigAsEndpointAgentSelectorConfig(v *EndpointAgentLabelsSelectorConfig) EndpointAgentSelectorConfig`

EndpointAgentLabelsSelectorConfigAsEndpointAgentSelectorConfig wraps a EndpointAgentLabelsSelectorConfig in EndpointAgentSelectorConfig.

### EndpointAgentTagsSelectorConfigAsEndpointAgentSelectorConfig

`func EndpointAgentTagsSelectorConfigAsEndpointAgentSelectorConfig(v *EndpointAgentTagsSelectorConfig) EndpointAgentSelectorConfig`

EndpointAgentTagsSelectorConfigAsEndpointAgentSelectorConfig wraps a EndpointAgentTagsSelectorConfig in EndpointAgentSelectorConfig.

### GetActualInstance

`func (obj *EndpointAgentSelectorConfig) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


