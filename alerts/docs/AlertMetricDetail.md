# AlertMetricDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | Pointer to [**EndAlertMetrics**](EndAlertMetrics.md) |  | [optional] 
**Id** | Pointer to **string** | Unique metric detail id. | [optional] 
**Name** | Pointer to **string** | Geolocation of the alert. | [optional] 
**Start** | Pointer to [**StartAlertMetrics**](StartAlertMetrics.md) |  | [optional] 
**State** | Pointer to [**State**](State.md) |  | [optional] 
**Type** | Pointer to **string** | Type of the alert metric. | [optional] 

## Methods

### NewAlertMetricDetail

`func NewAlertMetricDetail() *AlertMetricDetail`

NewAlertMetricDetail instantiates a new AlertMetricDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertMetricDetailWithDefaults

`func NewAlertMetricDetailWithDefaults() *AlertMetricDetail`

NewAlertMetricDetailWithDefaults instantiates a new AlertMetricDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *AlertMetricDetail) GetEnd() EndAlertMetrics`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *AlertMetricDetail) GetEndOk() (*EndAlertMetrics, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *AlertMetricDetail) SetEnd(v EndAlertMetrics)`

SetEnd sets End field to given value.

### HasEnd

`func (o *AlertMetricDetail) HasEnd() bool`

HasEnd returns a boolean if a field has been set.


### GetId

`func (o *AlertMetricDetail) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AlertMetricDetail) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AlertMetricDetail) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AlertMetricDetail) HasId() bool`

HasId returns a boolean if a field has been set.


### GetName

`func (o *AlertMetricDetail) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AlertMetricDetail) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AlertMetricDetail) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AlertMetricDetail) HasName() bool`

HasName returns a boolean if a field has been set.


### GetStart

`func (o *AlertMetricDetail) GetStart() StartAlertMetrics`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *AlertMetricDetail) GetStartOk() (*StartAlertMetrics, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *AlertMetricDetail) SetStart(v StartAlertMetrics)`

SetStart sets Start field to given value.

### HasStart

`func (o *AlertMetricDetail) HasStart() bool`

HasStart returns a boolean if a field has been set.


### GetState

`func (o *AlertMetricDetail) GetState() State`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *AlertMetricDetail) GetStateOk() (*State, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *AlertMetricDetail) SetState(v State)`

SetState sets State field to given value.

### HasState

`func (o *AlertMetricDetail) HasState() bool`

HasState returns a boolean if a field has been set.


### GetType

`func (o *AlertMetricDetail) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AlertMetricDetail) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AlertMetricDetail) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AlertMetricDetail) HasType() bool`

HasType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


