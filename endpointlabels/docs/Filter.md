# Filter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | Pointer to [**FilterType**](FilterType.md) |  | [optional] 
**Values** | Pointer to **[]string** |  | [optional] 
**Mode** | Pointer to [**LabelFilterMode**](LabelFilterMode.md) |  | [optional] 

## Methods

### NewFilter

`func NewFilter() *Filter`

NewFilter instantiates a new Filter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFilterWithDefaults

`func NewFilterWithDefaults() *Filter`

NewFilterWithDefaults instantiates a new Filter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *Filter) GetKey() FilterType`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Filter) GetKeyOk() (*FilterType, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Filter) SetKey(v FilterType)`

SetKey sets Key field to given value.

### HasKey

`func (o *Filter) HasKey() bool`

HasKey returns a boolean if a field has been set.


### GetValues

`func (o *Filter) GetValues() []string`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *Filter) GetValuesOk() ([]string, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *Filter) SetValues(v []string)`

SetValues sets Values field to given value.

### HasValues

`func (o *Filter) HasValues() bool`

HasValues returns a boolean if a field has been set.


### GetMode

`func (o *Filter) GetMode() LabelFilterMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *Filter) GetModeOk() (*LabelFilterMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *Filter) SetMode(v LabelFilterMode)`

SetMode sets Mode field to given value.

### HasMode

`func (o *Filter) HasMode() bool`

HasMode returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


