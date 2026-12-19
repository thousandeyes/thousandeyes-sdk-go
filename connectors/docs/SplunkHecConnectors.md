# SplunkHecConnectors

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Items** | Pointer to [**[]SplunkHecConnector**](SplunkHecConnector.md) |  | [optional]
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional]

## Methods

### NewSplunkHecConnectors

`func NewSplunkHecConnectors() *SplunkHecConnectors`

NewSplunkHecConnectors instantiates a new SplunkHecConnectors object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSplunkHecConnectorsWithDefaults

`func NewSplunkHecConnectorsWithDefaults() *SplunkHecConnectors`

NewSplunkHecConnectorsWithDefaults instantiates a new SplunkHecConnectors object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetItems

`func (o *SplunkHecConnectors) GetItems() []SplunkHecConnector`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *SplunkHecConnectors) GetItemsOk() ([]SplunkHecConnector, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *SplunkHecConnectors) SetItems(v []SplunkHecConnector)`

SetItems sets Items field to given value.

### HasItems

`func (o *SplunkHecConnectors) HasItems() bool`

HasItems returns a boolean if a field has been set.


### GetLinks

`func (o *SplunkHecConnectors) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *SplunkHecConnectors) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *SplunkHecConnectors) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *SplunkHecConnectors) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
