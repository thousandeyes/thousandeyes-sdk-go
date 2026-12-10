# EndpointTestBase

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**Links** | Pointer to [**EndpointTestLinks**](EndpointTestLinks.md) |  | [optional] 
**AgentSelectorConfig** | Pointer to [**EndpointAgentSelectorConfig**](EndpointAgentSelectorConfig.md) |  | [optional] 
**CreatedDate** | Pointer to **time.Time** | UTC created date (ISO date-time format). | [optional] [readonly] 
**IsPrioritized** | Pointer to **bool** | Indicates whether the test should be prioritized when the number of tests assigned to an agent exceeds the license limit. | [optional] [default to false]
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**IsEnabled** | Pointer to **bool** | Indicates if test is enabled. | [optional] [default to true]
**IsSavedEvent** | Pointer to **bool** | Indicates if the test is a saved event.  **Note**: **Saved Events** are now called **Private Snapshots** in the user interface. This change does not affect API.  | [optional] [readonly] 
**HasPathTraceInSession** | Pointer to **bool** | Enables \&quot;in session\&quot; path trace. When enabled, this option initiates a TCP session with the target server and sends path trace packets within the established TCP session. | [optional] 
**Labels** | Pointer to [**[]TestLabel**](TestLabel.md) | Labels to which the test is assigned. This field is not returned for Instant Tests. | [optional] [readonly] 
**ModifiedDate** | Pointer to **time.Time** | UTC last modification date (ISO date-time format). | [optional] [readonly] 
**NetworkMeasurements** | Pointer to **bool** | Enable or disable network measurements. Set to true to enable or false to disable network measurements. | [optional] [default to true]
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**IpVersion** | Pointer to **string** | For reading current network test configurations, the IP version of the test. Values include V4_ONLY, V6_ONLY, V6_PREFER, and OS_DEFAULT. | [optional] 
**Server** | Pointer to **string** | Target domain name or IP address. | [optional] 
**TestId** | Pointer to **string** | Each test is assigned a unique ID to access test data from other endpoints. | [optional] [readonly] 
**TestName** | Pointer to **string** | Name of the test. | [optional] 
**Type** | [**EndpointScheduledTestType**](EndpointScheduledTestType.md) |  | 
**TcpProbeMode** | Pointer to [**TestProbeModeResponse**](TestProbeModeResponse.md) |  | [optional] [default to "auto"]

## Methods

### NewEndpointTestBase

`func NewEndpointTestBase(type_ EndpointScheduledTestType) *EndpointTestBase`

NewEndpointTestBase instantiates a new EndpointTestBase object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointTestBaseWithDefaults

`func NewEndpointTestBaseWithDefaults() *EndpointTestBase`

NewEndpointTestBaseWithDefaults instantiates a new EndpointTestBase object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *EndpointTestBase) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EndpointTestBase) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EndpointTestBase) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EndpointTestBase) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetLinks

`func (o *EndpointTestBase) GetLinks() EndpointTestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EndpointTestBase) GetLinksOk() (*EndpointTestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EndpointTestBase) SetLinks(v EndpointTestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EndpointTestBase) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetAgentSelectorConfig

`func (o *EndpointTestBase) GetAgentSelectorConfig() EndpointAgentSelectorConfig`

GetAgentSelectorConfig returns the AgentSelectorConfig field if non-nil, zero value otherwise.

### GetAgentSelectorConfigOk

`func (o *EndpointTestBase) GetAgentSelectorConfigOk() (*EndpointAgentSelectorConfig, bool)`

GetAgentSelectorConfigOk returns a tuple with the AgentSelectorConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorConfig

`func (o *EndpointTestBase) SetAgentSelectorConfig(v EndpointAgentSelectorConfig)`

SetAgentSelectorConfig sets AgentSelectorConfig field to given value.

### HasAgentSelectorConfig

`func (o *EndpointTestBase) HasAgentSelectorConfig() bool`

HasAgentSelectorConfig returns a boolean if a field has been set.


### GetCreatedDate

`func (o *EndpointTestBase) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *EndpointTestBase) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *EndpointTestBase) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *EndpointTestBase) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetIsPrioritized

`func (o *EndpointTestBase) GetIsPrioritized() bool`

GetIsPrioritized returns the IsPrioritized field if non-nil, zero value otherwise.

### GetIsPrioritizedOk

`func (o *EndpointTestBase) GetIsPrioritizedOk() (*bool, bool)`

GetIsPrioritizedOk returns a tuple with the IsPrioritized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrioritized

`func (o *EndpointTestBase) SetIsPrioritized(v bool)`

SetIsPrioritized sets IsPrioritized field to given value.

### HasIsPrioritized

`func (o *EndpointTestBase) HasIsPrioritized() bool`

HasIsPrioritized returns a boolean if a field has been set.


### GetInterval

`func (o *EndpointTestBase) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EndpointTestBase) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EndpointTestBase) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EndpointTestBase) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetIsEnabled

`func (o *EndpointTestBase) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *EndpointTestBase) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *EndpointTestBase) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *EndpointTestBase) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetIsSavedEvent

`func (o *EndpointTestBase) GetIsSavedEvent() bool`

GetIsSavedEvent returns the IsSavedEvent field if non-nil, zero value otherwise.

### GetIsSavedEventOk

`func (o *EndpointTestBase) GetIsSavedEventOk() (*bool, bool)`

GetIsSavedEventOk returns a tuple with the IsSavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSavedEvent

`func (o *EndpointTestBase) SetIsSavedEvent(v bool)`

SetIsSavedEvent sets IsSavedEvent field to given value.

### HasIsSavedEvent

`func (o *EndpointTestBase) HasIsSavedEvent() bool`

HasIsSavedEvent returns a boolean if a field has been set.


### GetHasPathTraceInSession

`func (o *EndpointTestBase) GetHasPathTraceInSession() bool`

GetHasPathTraceInSession returns the HasPathTraceInSession field if non-nil, zero value otherwise.

### GetHasPathTraceInSessionOk

`func (o *EndpointTestBase) GetHasPathTraceInSessionOk() (*bool, bool)`

GetHasPathTraceInSessionOk returns a tuple with the HasPathTraceInSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPathTraceInSession

`func (o *EndpointTestBase) SetHasPathTraceInSession(v bool)`

SetHasPathTraceInSession sets HasPathTraceInSession field to given value.

### HasHasPathTraceInSession

`func (o *EndpointTestBase) HasHasPathTraceInSession() bool`

HasHasPathTraceInSession returns a boolean if a field has been set.


### GetLabels

`func (o *EndpointTestBase) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *EndpointTestBase) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *EndpointTestBase) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *EndpointTestBase) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetModifiedDate

`func (o *EndpointTestBase) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *EndpointTestBase) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *EndpointTestBase) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *EndpointTestBase) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *EndpointTestBase) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *EndpointTestBase) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *EndpointTestBase) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *EndpointTestBase) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointTestBase) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointTestBase) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointTestBase) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointTestBase) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetIpVersion

`func (o *EndpointTestBase) GetIpVersion() string`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *EndpointTestBase) GetIpVersionOk() (*string, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *EndpointTestBase) SetIpVersion(v string)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *EndpointTestBase) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.


### GetServer

`func (o *EndpointTestBase) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *EndpointTestBase) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *EndpointTestBase) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *EndpointTestBase) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetTestId

`func (o *EndpointTestBase) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *EndpointTestBase) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *EndpointTestBase) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *EndpointTestBase) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointTestBase) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointTestBase) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointTestBase) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *EndpointTestBase) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *EndpointTestBase) GetType() EndpointScheduledTestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EndpointTestBase) GetTypeOk() (*EndpointScheduledTestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EndpointTestBase) SetType(v EndpointScheduledTestType)`

SetType sets Type field to given value.


### GetTcpProbeMode

`func (o *EndpointTestBase) GetTcpProbeMode() TestProbeModeResponse`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointTestBase) GetTcpProbeModeOk() (*TestProbeModeResponse, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointTestBase) SetTcpProbeMode(v TestProbeModeResponse)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointTestBase) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


