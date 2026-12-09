# ApiDataPointGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupProperty** | Pointer to **string** | Defines the criterion used to aggregate data points under specific group values. | [optional] 
**GroupValue** | Pointer to **string** | The value of a group. | [optional] 

## Methods

### NewApiDataPointGroup

`func NewApiDataPointGroup() *ApiDataPointGroup`

NewApiDataPointGroup instantiates a new ApiDataPointGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDataPointGroupWithDefaults

`func NewApiDataPointGroupWithDefaults() *ApiDataPointGroup`

NewApiDataPointGroupWithDefaults instantiates a new ApiDataPointGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupProperty

`func (o *ApiDataPointGroup) GetGroupProperty() string`

GetGroupProperty returns the GroupProperty field if non-nil, zero value otherwise.

### GetGroupPropertyOk

`func (o *ApiDataPointGroup) GetGroupPropertyOk() (*string, bool)`

GetGroupPropertyOk returns a tuple with the GroupProperty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupProperty

`func (o *ApiDataPointGroup) SetGroupProperty(v string)`

SetGroupProperty sets GroupProperty field to given value.

### HasGroupProperty

`func (o *ApiDataPointGroup) HasGroupProperty() bool`

HasGroupProperty returns a boolean if a field has been set.


### GetGroupValue

`func (o *ApiDataPointGroup) GetGroupValue() string`

GetGroupValue returns the GroupValue field if non-nil, zero value otherwise.

### GetGroupValueOk

`func (o *ApiDataPointGroup) GetGroupValueOk() (*string, bool)`

GetGroupValueOk returns a tuple with the GroupValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupValue

`func (o *ApiDataPointGroup) SetGroupValue(v string)`

SetGroupValue sets GroupValue field to given value.

### HasGroupValue

`func (o *ApiDataPointGroup) HasGroupValue() bool`

HasGroupValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


