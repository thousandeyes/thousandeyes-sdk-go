# ApiAgentStatusSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Online** | Pointer to **int32** | Shows the number of agents with an online status. | [optional] 
**Offline** | Pointer to **int32** | Shows the number of agents with an offline status. | [optional] 
**Disabled** | Pointer to **int32** | Shows the number of agents with disabled status. | [optional] 

## Methods

### NewApiAgentStatusSummary

`func NewApiAgentStatusSummary() *ApiAgentStatusSummary`

NewApiAgentStatusSummary instantiates a new ApiAgentStatusSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiAgentStatusSummaryWithDefaults

`func NewApiAgentStatusSummaryWithDefaults() *ApiAgentStatusSummary`

NewApiAgentStatusSummaryWithDefaults instantiates a new ApiAgentStatusSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOnline

`func (o *ApiAgentStatusSummary) GetOnline() int32`

GetOnline returns the Online field if non-nil, zero value otherwise.

### GetOnlineOk

`func (o *ApiAgentStatusSummary) GetOnlineOk() (*int32, bool)`

GetOnlineOk returns a tuple with the Online field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnline

`func (o *ApiAgentStatusSummary) SetOnline(v int32)`

SetOnline sets Online field to given value.

### HasOnline

`func (o *ApiAgentStatusSummary) HasOnline() bool`

HasOnline returns a boolean if a field has been set.


### GetOffline

`func (o *ApiAgentStatusSummary) GetOffline() int32`

GetOffline returns the Offline field if non-nil, zero value otherwise.

### GetOfflineOk

`func (o *ApiAgentStatusSummary) GetOfflineOk() (*int32, bool)`

GetOfflineOk returns a tuple with the Offline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffline

`func (o *ApiAgentStatusSummary) SetOffline(v int32)`

SetOffline sets Offline field to given value.

### HasOffline

`func (o *ApiAgentStatusSummary) HasOffline() bool`

HasOffline returns a boolean if a field has been set.


### GetDisabled

`func (o *ApiAgentStatusSummary) GetDisabled() int32`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *ApiAgentStatusSummary) GetDisabledOk() (*int32, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *ApiAgentStatusSummary) SetDisabled(v int32)`

SetDisabled sets Disabled field to given value.

### HasDisabled

`func (o *ApiAgentStatusSummary) HasDisabled() bool`

HasDisabled returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


