# AgentDetails

## Composed model

`AgentDetails` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[CloudAgentDetail](CloudAgentDetail.md) | `CloudAgentDetail`
[EnterpriseAgentDetail](EnterpriseAgentDetail.md) | `EnterpriseAgentDetail`
[EnterpriseAgentClusterDetail](EnterpriseAgentClusterDetail.md) | `EnterpriseAgentClusterDetail`

The `agentType` property determines which type is used.

## Methods

### CloudAgentDetailAsAgentDetails

`func CloudAgentDetailAsAgentDetails(v *CloudAgentDetail) AgentDetails`

CloudAgentDetailAsAgentDetails wraps a CloudAgentDetail in AgentDetails.

### EnterpriseAgentDetailAsAgentDetails

`func EnterpriseAgentDetailAsAgentDetails(v *EnterpriseAgentDetail) AgentDetails`

EnterpriseAgentDetailAsAgentDetails wraps a EnterpriseAgentDetail in AgentDetails.

### EnterpriseAgentClusterDetailAsAgentDetails

`func EnterpriseAgentClusterDetailAsAgentDetails(v *EnterpriseAgentClusterDetail) AgentDetails`

EnterpriseAgentClusterDetailAsAgentDetails wraps a EnterpriseAgentClusterDetail in AgentDetails.

### GetActualInstance

`func (obj *AgentDetails) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


