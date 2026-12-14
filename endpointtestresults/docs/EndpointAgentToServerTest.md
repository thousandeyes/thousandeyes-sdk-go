# EndpointAgentToServerTest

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
**Type** | **string** | Type of test being queried. | [readonly] 
**TcpProbeMode** | Pointer to [**TestProbeModeResponse**](TestProbeModeResponse.md) |  | [optional] [default to "auto"]
**Port** | Pointer to **int32** | Port number. | [optional] [default to 443]

## Methods

### NewEndpointAgentToServerTest

`func NewEndpointAgentToServerTest(type_ string) *EndpointAgentToServerTest`

NewEndpointAgentToServerTest instantiates a new EndpointAgentToServerTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentToServerTestWithDefaults

`func NewEndpointAgentToServerTestWithDefaults() *EndpointAgentToServerTest`

NewEndpointAgentToServerTestWithDefaults instantiates a new EndpointAgentToServerTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *EndpointAgentToServerTest) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EndpointAgentToServerTest) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EndpointAgentToServerTest) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EndpointAgentToServerTest) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetLinks

`func (o *EndpointAgentToServerTest) GetLinks() EndpointTestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EndpointAgentToServerTest) GetLinksOk() (*EndpointTestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EndpointAgentToServerTest) SetLinks(v EndpointTestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EndpointAgentToServerTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetAgentSelectorConfig

`func (o *EndpointAgentToServerTest) GetAgentSelectorConfig() EndpointAgentSelectorConfig`

GetAgentSelectorConfig returns the AgentSelectorConfig field if non-nil, zero value otherwise.

### GetAgentSelectorConfigOk

`func (o *EndpointAgentToServerTest) GetAgentSelectorConfigOk() (*EndpointAgentSelectorConfig, bool)`

GetAgentSelectorConfigOk returns a tuple with the AgentSelectorConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorConfig

`func (o *EndpointAgentToServerTest) SetAgentSelectorConfig(v EndpointAgentSelectorConfig)`

SetAgentSelectorConfig sets AgentSelectorConfig field to given value.

### HasAgentSelectorConfig

`func (o *EndpointAgentToServerTest) HasAgentSelectorConfig() bool`

HasAgentSelectorConfig returns a boolean if a field has been set.


### GetCreatedDate

`func (o *EndpointAgentToServerTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *EndpointAgentToServerTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *EndpointAgentToServerTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *EndpointAgentToServerTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetIsPrioritized

`func (o *EndpointAgentToServerTest) GetIsPrioritized() bool`

GetIsPrioritized returns the IsPrioritized field if non-nil, zero value otherwise.

### GetIsPrioritizedOk

`func (o *EndpointAgentToServerTest) GetIsPrioritizedOk() (*bool, bool)`

GetIsPrioritizedOk returns a tuple with the IsPrioritized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrioritized

`func (o *EndpointAgentToServerTest) SetIsPrioritized(v bool)`

SetIsPrioritized sets IsPrioritized field to given value.

### HasIsPrioritized

`func (o *EndpointAgentToServerTest) HasIsPrioritized() bool`

HasIsPrioritized returns a boolean if a field has been set.


### GetInterval

`func (o *EndpointAgentToServerTest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EndpointAgentToServerTest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EndpointAgentToServerTest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EndpointAgentToServerTest) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetIsEnabled

`func (o *EndpointAgentToServerTest) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *EndpointAgentToServerTest) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *EndpointAgentToServerTest) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *EndpointAgentToServerTest) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetIsSavedEvent

`func (o *EndpointAgentToServerTest) GetIsSavedEvent() bool`

GetIsSavedEvent returns the IsSavedEvent field if non-nil, zero value otherwise.

### GetIsSavedEventOk

`func (o *EndpointAgentToServerTest) GetIsSavedEventOk() (*bool, bool)`

GetIsSavedEventOk returns a tuple with the IsSavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSavedEvent

`func (o *EndpointAgentToServerTest) SetIsSavedEvent(v bool)`

SetIsSavedEvent sets IsSavedEvent field to given value.

### HasIsSavedEvent

`func (o *EndpointAgentToServerTest) HasIsSavedEvent() bool`

HasIsSavedEvent returns a boolean if a field has been set.


### GetHasPathTraceInSession

`func (o *EndpointAgentToServerTest) GetHasPathTraceInSession() bool`

GetHasPathTraceInSession returns the HasPathTraceInSession field if non-nil, zero value otherwise.

### GetHasPathTraceInSessionOk

`func (o *EndpointAgentToServerTest) GetHasPathTraceInSessionOk() (*bool, bool)`

GetHasPathTraceInSessionOk returns a tuple with the HasPathTraceInSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPathTraceInSession

`func (o *EndpointAgentToServerTest) SetHasPathTraceInSession(v bool)`

SetHasPathTraceInSession sets HasPathTraceInSession field to given value.

### HasHasPathTraceInSession

`func (o *EndpointAgentToServerTest) HasHasPathTraceInSession() bool`

HasHasPathTraceInSession returns a boolean if a field has been set.


### GetLabels

`func (o *EndpointAgentToServerTest) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *EndpointAgentToServerTest) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *EndpointAgentToServerTest) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *EndpointAgentToServerTest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetModifiedDate

`func (o *EndpointAgentToServerTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *EndpointAgentToServerTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *EndpointAgentToServerTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *EndpointAgentToServerTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *EndpointAgentToServerTest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *EndpointAgentToServerTest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *EndpointAgentToServerTest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *EndpointAgentToServerTest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointAgentToServerTest) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointAgentToServerTest) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointAgentToServerTest) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointAgentToServerTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetIpVersion

`func (o *EndpointAgentToServerTest) GetIpVersion() string`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *EndpointAgentToServerTest) GetIpVersionOk() (*string, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *EndpointAgentToServerTest) SetIpVersion(v string)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *EndpointAgentToServerTest) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.


### GetServer

`func (o *EndpointAgentToServerTest) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *EndpointAgentToServerTest) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *EndpointAgentToServerTest) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *EndpointAgentToServerTest) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetTestId

`func (o *EndpointAgentToServerTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *EndpointAgentToServerTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *EndpointAgentToServerTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *EndpointAgentToServerTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointAgentToServerTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointAgentToServerTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointAgentToServerTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *EndpointAgentToServerTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *EndpointAgentToServerTest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EndpointAgentToServerTest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EndpointAgentToServerTest) SetType(v string)`

SetType sets Type field to given value.


### GetTcpProbeMode

`func (o *EndpointAgentToServerTest) GetTcpProbeMode() TestProbeModeResponse`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointAgentToServerTest) GetTcpProbeModeOk() (*TestProbeModeResponse, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointAgentToServerTest) SetTcpProbeMode(v TestProbeModeResponse)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointAgentToServerTest) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetPort

`func (o *EndpointAgentToServerTest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *EndpointAgentToServerTest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *EndpointAgentToServerTest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *EndpointAgentToServerTest) HasPort() bool`

HasPort returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


