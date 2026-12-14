# ApiContextFilterRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Context** | [**[]ApiDataSourceFilters**](ApiDataSourceFilters.md) | List of filters to be applied to a dashboard. | 
**Name** | **string** | The name of the dashboard filter, this must be unique. | 
**Description** | Pointer to **string** | An optional description of the filter. | [optional] 

## Methods

### NewApiContextFilterRequest

`func NewApiContextFilterRequest(context []ApiDataSourceFilters, name string) *ApiContextFilterRequest`

NewApiContextFilterRequest instantiates a new ApiContextFilterRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiContextFilterRequestWithDefaults

`func NewApiContextFilterRequestWithDefaults() *ApiContextFilterRequest`

NewApiContextFilterRequestWithDefaults instantiates a new ApiContextFilterRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContext

`func (o *ApiContextFilterRequest) GetContext() []ApiDataSourceFilters`

GetContext returns the Context field if non-nil, zero value otherwise.

### GetContextOk

`func (o *ApiContextFilterRequest) GetContextOk() ([]ApiDataSourceFilters, bool)`

GetContextOk returns a tuple with the Context field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContext

`func (o *ApiContextFilterRequest) SetContext(v []ApiDataSourceFilters)`

SetContext sets Context field to given value.


### GetName

`func (o *ApiContextFilterRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiContextFilterRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiContextFilterRequest) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *ApiContextFilterRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ApiContextFilterRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ApiContextFilterRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ApiContextFilterRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


