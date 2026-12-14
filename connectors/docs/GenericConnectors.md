# GenericConnectors

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Items** | Pointer to [**[]GenericConnector**](GenericConnector.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewGenericConnectors

`func NewGenericConnectors() *GenericConnectors`

NewGenericConnectors instantiates a new GenericConnectors object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGenericConnectorsWithDefaults

`func NewGenericConnectorsWithDefaults() *GenericConnectors`

NewGenericConnectorsWithDefaults instantiates a new GenericConnectors object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetItems

`func (o *GenericConnectors) GetItems() []GenericConnector`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *GenericConnectors) GetItemsOk() ([]GenericConnector, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *GenericConnectors) SetItems(v []GenericConnector)`

SetItems sets Items field to given value.

### HasItems

`func (o *GenericConnectors) HasItems() bool`

HasItems returns a boolean if a field has been set.


### GetLinks

`func (o *GenericConnectors) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *GenericConnectors) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *GenericConnectors) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *GenericConnectors) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


