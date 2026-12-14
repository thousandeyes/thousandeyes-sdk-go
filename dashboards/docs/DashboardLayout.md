# DashboardLayout

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LayoutId** | Pointer to **string** | Unique identifier for the layout. | [optional] 
**Type** | [**DashboardLayoutType**](DashboardLayoutType.md) |  | 
**Details** | Pointer to [**NullableDashboardLayoutDetails**](DashboardLayoutDetails.md) |  | [optional] 

## Methods

### NewDashboardLayout

`func NewDashboardLayout(type_ DashboardLayoutType) *DashboardLayout`

NewDashboardLayout instantiates a new DashboardLayout object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardLayoutWithDefaults

`func NewDashboardLayoutWithDefaults() *DashboardLayout`

NewDashboardLayoutWithDefaults instantiates a new DashboardLayout object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLayoutId

`func (o *DashboardLayout) GetLayoutId() string`

GetLayoutId returns the LayoutId field if non-nil, zero value otherwise.

### GetLayoutIdOk

`func (o *DashboardLayout) GetLayoutIdOk() (*string, bool)`

GetLayoutIdOk returns a tuple with the LayoutId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayoutId

`func (o *DashboardLayout) SetLayoutId(v string)`

SetLayoutId sets LayoutId field to given value.

### HasLayoutId

`func (o *DashboardLayout) HasLayoutId() bool`

HasLayoutId returns a boolean if a field has been set.


### GetType

`func (o *DashboardLayout) GetType() DashboardLayoutType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DashboardLayout) GetTypeOk() (*DashboardLayoutType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DashboardLayout) SetType(v DashboardLayoutType)`

SetType sets Type field to given value.


### GetDetails

`func (o *DashboardLayout) GetDetails() DashboardLayoutDetails`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *DashboardLayout) GetDetailsOk() (*DashboardLayoutDetails, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *DashboardLayout) SetDetails(v DashboardLayoutDetails)`

SetDetails sets Details field to given value.

### HasDetails

`func (o *DashboardLayout) HasDetails() bool`

HasDetails returns a boolean if a field has been set.

### SetDetailsNil

`func (o *DashboardLayout) SetDetailsNil()`

SetDetailsNil sets the value for Details to be an explicit nil

### UnsetDetails

`func (o *DashboardLayout) UnsetDetails()`

UnsetDetails ensures that no value is present for Details, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


