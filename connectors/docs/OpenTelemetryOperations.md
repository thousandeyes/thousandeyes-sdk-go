# OpenTelemetryOperations

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Items** | Pointer to [**[]OpenTelemetryOperation**](OpenTelemetryOperation.md) |  | [optional]
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional]

## Methods

### NewOpenTelemetryOperations

`func NewOpenTelemetryOperations() *OpenTelemetryOperations`

NewOpenTelemetryOperations instantiates a new OpenTelemetryOperations object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryOperationsWithDefaults

`func NewOpenTelemetryOperationsWithDefaults() *OpenTelemetryOperations`

NewOpenTelemetryOperationsWithDefaults instantiates a new OpenTelemetryOperations object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetItems

`func (o *OpenTelemetryOperations) GetItems() []OpenTelemetryOperation`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *OpenTelemetryOperations) GetItemsOk() ([]OpenTelemetryOperation, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *OpenTelemetryOperations) SetItems(v []OpenTelemetryOperation)`

SetItems sets Items field to given value.

### HasItems

`func (o *OpenTelemetryOperations) HasItems() bool`

HasItems returns a boolean if a field has been set.


### GetLinks

`func (o *OpenTelemetryOperations) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *OpenTelemetryOperations) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *OpenTelemetryOperations) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *OpenTelemetryOperations) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
