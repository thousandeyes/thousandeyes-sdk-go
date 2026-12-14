# DynamicTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**Links** | Pointer to [**DynamicTestLinks**](DynamicTestLinks.md) |  | [optional] 
**AgentSelectorConfig** | Pointer to [**EndpointAgentSelectorConfig**](EndpointAgentSelectorConfig.md) |  | [optional] 
**Application** | Pointer to **string** | Which supported application to monitor, can be one of &#x60;webex&#x60;, &#x60;zoom&#x60;, &#x60;microsoft-teams&#x60;. | [optional] 
**CreatedDate** | Pointer to **time.Time** | UTC created date (ISO date-time format). | [optional] [readonly] 
**IsPrioritized** | Pointer to **bool** | Indicates whether the test should be prioritized when the number of tests assigned to an agent exceeds the license limit. | [optional] [default to false]
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**IsEnabled** | Pointer to **bool** | Indicates if test is enabled. | [optional] [default to true]
**HasPathTraceInSession** | Pointer to **bool** | Enables \&quot;in session\&quot; path trace. When enabled, this option initiates a TCP session with the target server and sends path trace packets within the established TCP session. | [optional] 
**HasPing** | Pointer to **bool** | Optional flag indicating if the test should run ping. | [optional] [default to true]
**HasTraceroute** | Pointer to **bool** | Optional flag indicating if the test should run traceroute. | [optional] [default to true]
**ModifiedDate** | Pointer to **time.Time** | UTC last modification date (ISO date-time format). | [optional] [readonly] 
**NetworkMeasurements** | Pointer to **bool** | Enable or disable network measurements. Set to true to enable or false to disable network measurements. | [optional] [default to true]
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**IpVersion** | Pointer to **string** | For reading current network test configurations, the IP version of the test. Values include V4_ONLY, V6_ONLY, V6_PREFER, and OS_DEFAULT. | [optional] 
**TcpProbeMode** | Pointer to [**TestProbeModeResponse**](TestProbeModeResponse.md) |  | [optional] [default to "auto"]
**TestId** | Pointer to **string** | Each test is assigned a unique ID; this is used to access test information and results from other endpoints. | [optional] [readonly] 
**TestName** | Pointer to **string** | Name of the test. | [optional] 
**Labels** | Pointer to [**[]TestLabel**](TestLabel.md) | Labels to which the test is assigned. This field is not returned for Instant Tests. | [optional] [readonly] 

## Methods

### NewDynamicTest

`func NewDynamicTest() *DynamicTest`

NewDynamicTest instantiates a new DynamicTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDynamicTestWithDefaults

`func NewDynamicTestWithDefaults() *DynamicTest`

NewDynamicTestWithDefaults instantiates a new DynamicTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *DynamicTest) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *DynamicTest) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *DynamicTest) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *DynamicTest) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetLinks

`func (o *DynamicTest) GetLinks() DynamicTestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DynamicTest) GetLinksOk() (*DynamicTestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DynamicTest) SetLinks(v DynamicTestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DynamicTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetAgentSelectorConfig

`func (o *DynamicTest) GetAgentSelectorConfig() EndpointAgentSelectorConfig`

GetAgentSelectorConfig returns the AgentSelectorConfig field if non-nil, zero value otherwise.

### GetAgentSelectorConfigOk

`func (o *DynamicTest) GetAgentSelectorConfigOk() (*EndpointAgentSelectorConfig, bool)`

GetAgentSelectorConfigOk returns a tuple with the AgentSelectorConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorConfig

`func (o *DynamicTest) SetAgentSelectorConfig(v EndpointAgentSelectorConfig)`

SetAgentSelectorConfig sets AgentSelectorConfig field to given value.

### HasAgentSelectorConfig

`func (o *DynamicTest) HasAgentSelectorConfig() bool`

HasAgentSelectorConfig returns a boolean if a field has been set.


### GetApplication

`func (o *DynamicTest) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *DynamicTest) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *DynamicTest) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *DynamicTest) HasApplication() bool`

HasApplication returns a boolean if a field has been set.


### GetCreatedDate

`func (o *DynamicTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *DynamicTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *DynamicTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *DynamicTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetIsPrioritized

`func (o *DynamicTest) GetIsPrioritized() bool`

GetIsPrioritized returns the IsPrioritized field if non-nil, zero value otherwise.

### GetIsPrioritizedOk

`func (o *DynamicTest) GetIsPrioritizedOk() (*bool, bool)`

GetIsPrioritizedOk returns a tuple with the IsPrioritized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrioritized

`func (o *DynamicTest) SetIsPrioritized(v bool)`

SetIsPrioritized sets IsPrioritized field to given value.

### HasIsPrioritized

`func (o *DynamicTest) HasIsPrioritized() bool`

HasIsPrioritized returns a boolean if a field has been set.


### GetInterval

`func (o *DynamicTest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *DynamicTest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *DynamicTest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *DynamicTest) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetIsEnabled

`func (o *DynamicTest) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *DynamicTest) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *DynamicTest) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *DynamicTest) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetHasPathTraceInSession

`func (o *DynamicTest) GetHasPathTraceInSession() bool`

GetHasPathTraceInSession returns the HasPathTraceInSession field if non-nil, zero value otherwise.

### GetHasPathTraceInSessionOk

`func (o *DynamicTest) GetHasPathTraceInSessionOk() (*bool, bool)`

GetHasPathTraceInSessionOk returns a tuple with the HasPathTraceInSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPathTraceInSession

`func (o *DynamicTest) SetHasPathTraceInSession(v bool)`

SetHasPathTraceInSession sets HasPathTraceInSession field to given value.

### HasHasPathTraceInSession

`func (o *DynamicTest) HasHasPathTraceInSession() bool`

HasHasPathTraceInSession returns a boolean if a field has been set.


### GetHasPing

`func (o *DynamicTest) GetHasPing() bool`

GetHasPing returns the HasPing field if non-nil, zero value otherwise.

### GetHasPingOk

`func (o *DynamicTest) GetHasPingOk() (*bool, bool)`

GetHasPingOk returns a tuple with the HasPing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPing

`func (o *DynamicTest) SetHasPing(v bool)`

SetHasPing sets HasPing field to given value.

### HasHasPing

`func (o *DynamicTest) HasHasPing() bool`

HasHasPing returns a boolean if a field has been set.


### GetHasTraceroute

`func (o *DynamicTest) GetHasTraceroute() bool`

GetHasTraceroute returns the HasTraceroute field if non-nil, zero value otherwise.

### GetHasTracerouteOk

`func (o *DynamicTest) GetHasTracerouteOk() (*bool, bool)`

GetHasTracerouteOk returns a tuple with the HasTraceroute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasTraceroute

`func (o *DynamicTest) SetHasTraceroute(v bool)`

SetHasTraceroute sets HasTraceroute field to given value.

### HasHasTraceroute

`func (o *DynamicTest) HasHasTraceroute() bool`

HasHasTraceroute returns a boolean if a field has been set.


### GetModifiedDate

`func (o *DynamicTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *DynamicTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *DynamicTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *DynamicTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *DynamicTest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *DynamicTest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *DynamicTest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *DynamicTest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetProtocol

`func (o *DynamicTest) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *DynamicTest) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *DynamicTest) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *DynamicTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetIpVersion

`func (o *DynamicTest) GetIpVersion() string`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *DynamicTest) GetIpVersionOk() (*string, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *DynamicTest) SetIpVersion(v string)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *DynamicTest) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *DynamicTest) GetTcpProbeMode() TestProbeModeResponse`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *DynamicTest) GetTcpProbeModeOk() (*TestProbeModeResponse, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *DynamicTest) SetTcpProbeMode(v TestProbeModeResponse)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *DynamicTest) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetTestId

`func (o *DynamicTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *DynamicTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *DynamicTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *DynamicTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *DynamicTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *DynamicTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *DynamicTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *DynamicTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetLabels

`func (o *DynamicTest) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *DynamicTest) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *DynamicTest) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *DynamicTest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


