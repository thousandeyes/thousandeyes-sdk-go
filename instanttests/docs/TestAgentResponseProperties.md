# TestAgentResponseProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SourceIpAddress** | Pointer to **string** | IP address of the agent interface used as the source for the test. Returned when a source interface is selected. | [optional] [readonly] 

## Methods

### NewTestAgentResponseProperties

`func NewTestAgentResponseProperties() *TestAgentResponseProperties`

NewTestAgentResponseProperties instantiates a new TestAgentResponseProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestAgentResponsePropertiesWithDefaults

`func NewTestAgentResponsePropertiesWithDefaults() *TestAgentResponseProperties`

NewTestAgentResponsePropertiesWithDefaults instantiates a new TestAgentResponseProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSourceIpAddress

`func (o *TestAgentResponseProperties) GetSourceIpAddress() string`

GetSourceIpAddress returns the SourceIpAddress field if non-nil, zero value otherwise.

### GetSourceIpAddressOk

`func (o *TestAgentResponseProperties) GetSourceIpAddressOk() (*string, bool)`

GetSourceIpAddressOk returns a tuple with the SourceIpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIpAddress

`func (o *TestAgentResponseProperties) SetSourceIpAddress(v string)`

SetSourceIpAddress sets SourceIpAddress field to given value.

### HasSourceIpAddress

`func (o *TestAgentResponseProperties) HasSourceIpAddress() bool`

HasSourceIpAddress returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


