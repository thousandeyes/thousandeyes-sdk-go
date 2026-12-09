# WebhookOperation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**Name** | **string** |  | 
**Enabled** | Pointer to **bool** |  | [optional] 
**Category** | [**OperationCategory**](OperationCategory.md) |  | 
**Status** | [**OperationStatus**](OperationStatus.md) |  | 
**Path** | Pointer to **string** |  | [optional] 
**Payload** | Pointer to **string** | Handlebars template for the payload. | [optional] 
**Headers** | Pointer to [**[]Header**](Header.md) |  | [optional] 
**QueryParams** | Pointer to **string** | Handlebars template for the query params. Most compile into a proper JSON object where each object property will define the query param name and the object property value define the corresponding query param value. | [optional] 
**Type** | Pointer to [**OperationType**](OperationType.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewWebhookOperation

`func NewWebhookOperation(name string, category OperationCategory, status OperationStatus) *WebhookOperation`

NewWebhookOperation instantiates a new WebhookOperation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookOperationWithDefaults

`func NewWebhookOperationWithDefaults() *WebhookOperation`

NewWebhookOperationWithDefaults instantiates a new WebhookOperation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *WebhookOperation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WebhookOperation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WebhookOperation) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *WebhookOperation) HasId() bool`

HasId returns a boolean if a field has been set.


### GetName

`func (o *WebhookOperation) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WebhookOperation) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WebhookOperation) SetName(v string)`

SetName sets Name field to given value.


### GetEnabled

`func (o *WebhookOperation) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *WebhookOperation) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *WebhookOperation) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *WebhookOperation) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetCategory

`func (o *WebhookOperation) GetCategory() OperationCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *WebhookOperation) GetCategoryOk() (*OperationCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *WebhookOperation) SetCategory(v OperationCategory)`

SetCategory sets Category field to given value.


### GetStatus

`func (o *WebhookOperation) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *WebhookOperation) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *WebhookOperation) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.


### GetPath

`func (o *WebhookOperation) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *WebhookOperation) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *WebhookOperation) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *WebhookOperation) HasPath() bool`

HasPath returns a boolean if a field has been set.


### GetPayload

`func (o *WebhookOperation) GetPayload() string`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *WebhookOperation) GetPayloadOk() (*string, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *WebhookOperation) SetPayload(v string)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *WebhookOperation) HasPayload() bool`

HasPayload returns a boolean if a field has been set.


### GetHeaders

`func (o *WebhookOperation) GetHeaders() []Header`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *WebhookOperation) GetHeadersOk() ([]Header, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *WebhookOperation) SetHeaders(v []Header)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *WebhookOperation) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.


### GetQueryParams

`func (o *WebhookOperation) GetQueryParams() string`

GetQueryParams returns the QueryParams field if non-nil, zero value otherwise.

### GetQueryParamsOk

`func (o *WebhookOperation) GetQueryParamsOk() (*string, bool)`

GetQueryParamsOk returns a tuple with the QueryParams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueryParams

`func (o *WebhookOperation) SetQueryParams(v string)`

SetQueryParams sets QueryParams field to given value.

### HasQueryParams

`func (o *WebhookOperation) HasQueryParams() bool`

HasQueryParams returns a boolean if a field has been set.


### GetType

`func (o *WebhookOperation) GetType() OperationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *WebhookOperation) GetTypeOk() (*OperationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *WebhookOperation) SetType(v OperationType)`

SetType sets Type field to given value.

### HasType

`func (o *WebhookOperation) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *WebhookOperation) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *WebhookOperation) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *WebhookOperation) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *WebhookOperation) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


