# MonitorsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Monitors** | Pointer to **[]string** | Contains list of BGP monitor IDs (get &#x60;monitorId&#x60; from &#x60;/monitors&#x60; endpoint) | [optional] 

## Methods

### NewMonitorsRequest

`func NewMonitorsRequest() *MonitorsRequest`

NewMonitorsRequest instantiates a new MonitorsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorsRequestWithDefaults

`func NewMonitorsRequestWithDefaults() *MonitorsRequest`

NewMonitorsRequestWithDefaults instantiates a new MonitorsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonitors

`func (o *MonitorsRequest) GetMonitors() []string`

GetMonitors returns the Monitors field if non-nil, zero value otherwise.

### GetMonitorsOk

`func (o *MonitorsRequest) GetMonitorsOk() ([]string, bool)`

GetMonitorsOk returns a tuple with the Monitors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitors

`func (o *MonitorsRequest) SetMonitors(v []string)`

SetMonitors sets Monitors field to given value.

### HasMonitors

`func (o *MonitorsRequest) HasMonitors() bool`

HasMonitors returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


