# ApiReportDataComponentLabelMap

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupProperty** | Pointer to **string** | Defines the criterion used to aggregate data points under specific group values. | [optional] 
**GroupLabels** | Pointer to [**[]ApiReportDataComponentLabelMapEntry**](ApiReportDataComponentLabelMapEntry.md) | List of group labels. | [optional] 

## Methods

### NewApiReportDataComponentLabelMap

`func NewApiReportDataComponentLabelMap() *ApiReportDataComponentLabelMap`

NewApiReportDataComponentLabelMap instantiates a new ApiReportDataComponentLabelMap object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiReportDataComponentLabelMapWithDefaults

`func NewApiReportDataComponentLabelMapWithDefaults() *ApiReportDataComponentLabelMap`

NewApiReportDataComponentLabelMapWithDefaults instantiates a new ApiReportDataComponentLabelMap object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupProperty

`func (o *ApiReportDataComponentLabelMap) GetGroupProperty() string`

GetGroupProperty returns the GroupProperty field if non-nil, zero value otherwise.

### GetGroupPropertyOk

`func (o *ApiReportDataComponentLabelMap) GetGroupPropertyOk() (*string, bool)`

GetGroupPropertyOk returns a tuple with the GroupProperty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupProperty

`func (o *ApiReportDataComponentLabelMap) SetGroupProperty(v string)`

SetGroupProperty sets GroupProperty field to given value.

### HasGroupProperty

`func (o *ApiReportDataComponentLabelMap) HasGroupProperty() bool`

HasGroupProperty returns a boolean if a field has been set.


### GetGroupLabels

`func (o *ApiReportDataComponentLabelMap) GetGroupLabels() []ApiReportDataComponentLabelMapEntry`

GetGroupLabels returns the GroupLabels field if non-nil, zero value otherwise.

### GetGroupLabelsOk

`func (o *ApiReportDataComponentLabelMap) GetGroupLabelsOk() ([]ApiReportDataComponentLabelMapEntry, bool)`

GetGroupLabelsOk returns a tuple with the GroupLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupLabels

`func (o *ApiReportDataComponentLabelMap) SetGroupLabels(v []ApiReportDataComponentLabelMapEntry)`

SetGroupLabels sets GroupLabels field to given value.

### HasGroupLabels

`func (o *ApiReportDataComponentLabelMap) HasGroupLabels() bool`

HasGroupLabels returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


