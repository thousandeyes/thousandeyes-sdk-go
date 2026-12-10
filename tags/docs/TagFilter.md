# TagFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | Pointer to **string** | Filter key used for filtering.  When &#x60;scope&#x60; is &#x60;default&#x60;, accepted values are &#x60;agent-id&#x60;, &#x60;location&#x60;, &#x60;serial-number&#x60;, &#x60;public-network&#x60;, &#x60;local-network&#x60;, &#x60;connection&#x60;, &#x60;gateway&#x60;, &#x60;platform&#x60;, &#x60;nic-model&#x60;, &#x60;nic-driver-version&#x60;, &#x60;agent-type&#x60;, &#x60;proxy-target&#x60;, &#x60;vpn-vendor&#x60;, &#x60;vpn-gateway-address&#x60;, &#x60;vpn-target&#x60;, &#x60;vpn-client-network&#x60;, &#x60;vpn-client-address&#x60;, &#x60;ip-address-family&#x60;, &#x60;ssid&#x60;, &#x60;bssid&#x60;, &#x60;hostname&#x60;, &#x60;username&#x60;, and &#x60;asn&#x60;.  When &#x60;scope&#x60; is &#x60;custom&#x60;, use a user-defined check-in metadata key.  | [optional] 
**Values** | Pointer to **[]string** |  | [optional] 
**Mode** | Pointer to [**TagFilterMode**](TagFilterMode.md) |  | [optional] 
**Scope** | Pointer to [**TagFilterScope**](TagFilterScope.md) |  | [optional] [default to "default"]

## Methods

### NewTagFilter

`func NewTagFilter() *TagFilter`

NewTagFilter instantiates a new TagFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTagFilterWithDefaults

`func NewTagFilterWithDefaults() *TagFilter`

NewTagFilterWithDefaults instantiates a new TagFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *TagFilter) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *TagFilter) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *TagFilter) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *TagFilter) HasKey() bool`

HasKey returns a boolean if a field has been set.


### GetValues

`func (o *TagFilter) GetValues() []string`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *TagFilter) GetValuesOk() ([]string, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *TagFilter) SetValues(v []string)`

SetValues sets Values field to given value.

### HasValues

`func (o *TagFilter) HasValues() bool`

HasValues returns a boolean if a field has been set.


### GetMode

`func (o *TagFilter) GetMode() TagFilterMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *TagFilter) GetModeOk() (*TagFilterMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *TagFilter) SetMode(v TagFilterMode)`

SetMode sets Mode field to given value.

### HasMode

`func (o *TagFilter) HasMode() bool`

HasMode returns a boolean if a field has been set.


### GetScope

`func (o *TagFilter) GetScope() TagFilterScope`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *TagFilter) GetScopeOk() (*TagFilterScope, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *TagFilter) SetScope(v TagFilterScope)`

SetScope sets Scope field to given value.

### HasScope

`func (o *TagFilter) HasScope() bool`

HasScope returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


