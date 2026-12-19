# ConnectorAssignments

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Items** | Pointer to **[]string** |  | [optional]
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional]
**Connectors** | Pointer to [**[]ConnectorReference**](ConnectorReference.md) |  | [optional]

## Methods

### NewConnectorAssignments

`func NewConnectorAssignments() *ConnectorAssignments`

NewConnectorAssignments instantiates a new ConnectorAssignments object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConnectorAssignmentsWithDefaults

`func NewConnectorAssignmentsWithDefaults() *ConnectorAssignments`

NewConnectorAssignmentsWithDefaults instantiates a new ConnectorAssignments object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetItems

`func (o *ConnectorAssignments) GetItems() []string`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *ConnectorAssignments) GetItemsOk() ([]string, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *ConnectorAssignments) SetItems(v []string)`

SetItems sets Items field to given value.

### HasItems

`func (o *ConnectorAssignments) HasItems() bool`

HasItems returns a boolean if a field has been set.


### GetLinks

`func (o *ConnectorAssignments) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ConnectorAssignments) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ConnectorAssignments) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ConnectorAssignments) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetConnectors

`func (o *ConnectorAssignments) GetConnectors() []ConnectorReference`

GetConnectors returns the Connectors field if non-nil, zero value otherwise.

### GetConnectorsOk

`func (o *ConnectorAssignments) GetConnectorsOk() ([]ConnectorReference, bool)`

GetConnectorsOk returns a tuple with the Connectors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectors

`func (o *ConnectorAssignments) SetConnectors(v []ConnectorReference)`

SetConnectors sets Connectors field to given value.

### HasConnectors

`func (o *ConnectorAssignments) HasConnectors() bool`

HasConnectors returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
