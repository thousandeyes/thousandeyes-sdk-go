# ApiOutageFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartDate** | Pointer to **string** | Start of the time range. Must be paired with &#x60;endDate&#x60;. | [optional] 
**EndDate** | Pointer to **string** | End of the time range. Must be paired with &#x60;startDate&#x60;. | [optional] 
**Window** | Pointer to **string** | Specify a time period in the past for which to retrieve data. Alternative to specifying &#x60;startDate&#x60; and &#x60;endDate&#x60;. | [optional] 
**OutageScope** | Pointer to [**OutageScope**](OutageScope.md) |  | [optional] 
**ProviderName** | Pointer to **[]string** | The name used to identify the provider. | [optional] 
**ApplicationName** | Pointer to **[]string** | The name to identify the application. | [optional] 
**InterfaceNetwork** | Pointer to **[]string** | The name of the ASN (Interface Network). | [optional] 

## Methods

### NewApiOutageFilter

`func NewApiOutageFilter() *ApiOutageFilter`

NewApiOutageFilter instantiates a new ApiOutageFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiOutageFilterWithDefaults

`func NewApiOutageFilterWithDefaults() *ApiOutageFilter`

NewApiOutageFilterWithDefaults instantiates a new ApiOutageFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartDate

`func (o *ApiOutageFilter) GetStartDate() string`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *ApiOutageFilter) GetStartDateOk() (*string, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *ApiOutageFilter) SetStartDate(v string)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *ApiOutageFilter) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *ApiOutageFilter) GetEndDate() string`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ApiOutageFilter) GetEndDateOk() (*string, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ApiOutageFilter) SetEndDate(v string)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ApiOutageFilter) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetWindow

`func (o *ApiOutageFilter) GetWindow() string`

GetWindow returns the Window field if non-nil, zero value otherwise.

### GetWindowOk

`func (o *ApiOutageFilter) GetWindowOk() (*string, bool)`

GetWindowOk returns a tuple with the Window field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindow

`func (o *ApiOutageFilter) SetWindow(v string)`

SetWindow sets Window field to given value.

### HasWindow

`func (o *ApiOutageFilter) HasWindow() bool`

HasWindow returns a boolean if a field has been set.


### GetOutageScope

`func (o *ApiOutageFilter) GetOutageScope() OutageScope`

GetOutageScope returns the OutageScope field if non-nil, zero value otherwise.

### GetOutageScopeOk

`func (o *ApiOutageFilter) GetOutageScopeOk() (*OutageScope, bool)`

GetOutageScopeOk returns a tuple with the OutageScope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutageScope

`func (o *ApiOutageFilter) SetOutageScope(v OutageScope)`

SetOutageScope sets OutageScope field to given value.

### HasOutageScope

`func (o *ApiOutageFilter) HasOutageScope() bool`

HasOutageScope returns a boolean if a field has been set.


### GetProviderName

`func (o *ApiOutageFilter) GetProviderName() []string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *ApiOutageFilter) GetProviderNameOk() ([]string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *ApiOutageFilter) SetProviderName(v []string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *ApiOutageFilter) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.


### GetApplicationName

`func (o *ApiOutageFilter) GetApplicationName() []string`

GetApplicationName returns the ApplicationName field if non-nil, zero value otherwise.

### GetApplicationNameOk

`func (o *ApiOutageFilter) GetApplicationNameOk() ([]string, bool)`

GetApplicationNameOk returns a tuple with the ApplicationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplicationName

`func (o *ApiOutageFilter) SetApplicationName(v []string)`

SetApplicationName sets ApplicationName field to given value.

### HasApplicationName

`func (o *ApiOutageFilter) HasApplicationName() bool`

HasApplicationName returns a boolean if a field has been set.


### GetInterfaceNetwork

`func (o *ApiOutageFilter) GetInterfaceNetwork() []string`

GetInterfaceNetwork returns the InterfaceNetwork field if non-nil, zero value otherwise.

### GetInterfaceNetworkOk

`func (o *ApiOutageFilter) GetInterfaceNetworkOk() ([]string, bool)`

GetInterfaceNetworkOk returns a tuple with the InterfaceNetwork field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceNetwork

`func (o *ApiOutageFilter) SetInterfaceNetwork(v []string)`

SetInterfaceNetwork sets InterfaceNetwork field to given value.

### HasInterfaceNetwork

`func (o *ApiOutageFilter) HasInterfaceNetwork() bool`

HasInterfaceNetwork returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


