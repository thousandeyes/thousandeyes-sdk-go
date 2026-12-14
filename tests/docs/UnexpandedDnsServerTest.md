# UnexpandedDnsServerTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | [**TestInterval**](TestInterval.md) |  | [default to TESTINTERVAL__60]
**AlertsEnabled** | Pointer to **bool** | Indicates if alerts are enabled. | [optional] 
**Enabled** | Pointer to **bool** | Test is enabled. | [optional] [default to true]
**CreatedBy** | Pointer to **string** | User that created the test. | [optional] [readonly] 
**CreatedDate** | Pointer to **time.Time** | UTC created date (ISO date-time format). | [optional] [readonly] 
**Description** | Pointer to **string** | A description of the test. | [optional] 
**LiveShare** | Pointer to **bool** | Indicates if the test is shared with the account group. | [optional] [readonly] 
**ModifiedBy** | Pointer to **string** | User that modified the test. | [optional] [readonly] 
**ModifiedDate** | Pointer to **time.Time** | UTC last modification date (ISO date-time format). | [optional] [readonly] 
**SavedEvent** | Pointer to **bool** | Indicates if the test is a saved event.  **Note**: **Saved Events** are now called **Private Snapshots** in the user interface. This change does not affect API.  | [optional] [readonly] 
**TestId** | Pointer to **string** | Each test is assigned an unique ID; this is used to access test information and results from other endpoints. | [optional] [readonly] 
**TestName** | Pointer to **string** | The name of the test. Test name must be unique. | [optional] 
**Type** | Pointer to **string** |  | [optional] [readonly] 
**Links** | Pointer to [**TestLinks**](TestLinks.md) |  | [optional] 
**BandwidthMeasurements** | Pointer to **bool** | Set to &#x60;true&#x60; to enable bandwidth measurements, only applies to Enterprise agents assigned to the test. | [optional] 
**DnsServers** | [**[]TestDnsServer**](TestDnsServer.md) |  | 
**DnsTransportProtocol** | Pointer to [**TestDnsTransportProtocol**](TestDnsTransportProtocol.md) |  | [optional] [default to "udp"]
**Domain** | **string** | The target record for the test, with the record type suffixed. If no record type is specified, the test defaults to an ANY record. | 
**MtuMeasurements** | Pointer to **bool** | Set &#x60;true&#x60; to measure MTU sizes on network from agents to the target. | [optional] 
**NetworkMeasurements** | Pointer to **bool** | Enable or disable network measurements. Set to true to enable or false to disable network measurements. | [optional] [default to true]
**NumPathTraces** | Pointer to **int32** | Number of path traces executed by the agent. | [optional] [default to 3]
**PathTraceMode** | Pointer to [**TestPathTraceMode**](TestPathTraceMode.md) |  | [optional] [default to "classic"]
**ProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]
**Protocol** | Pointer to [**TestProtocol**](TestProtocol.md) |  | [optional] [default to "tcp"]
**RandomizedStartTime** | Pointer to **bool** | Indicates whether agents should randomize the start time in each test round. | [optional] [default to false]
**RecursiveQueries** | Pointer to **bool** | Set true to run query with RD (recursion desired) flag enabled. | [optional] 
**Ipv6Policy** | Pointer to [**TestIpv6Policy**](TestIpv6Policy.md) |  | [optional] [default to "use-agent-policy"]
**FixedPacketRate** | Pointer to **int32** | Sets packets rate sent to measure the network in packets per second. | [optional] 
**DnsQueryClass** | Pointer to [**DnsQueryClass**](DnsQueryClass.md) |  | [optional] 
**BgpMeasurements** | Pointer to **bool** | Set to &#x60;true&#x60; to enable bgp measurements. | [optional] [default to true]
**UsePublicBgp** | Pointer to **bool** | Indicate if all available public BGP monitors should be used, when ommited defaults to &#x60;bgpMeasurements&#x60; value. | [optional] [default to true]

## Methods

### NewUnexpandedDnsServerTest

`func NewUnexpandedDnsServerTest(interval TestInterval, dnsServers []TestDnsServer, domain string) *UnexpandedDnsServerTest`

NewUnexpandedDnsServerTest instantiates a new UnexpandedDnsServerTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUnexpandedDnsServerTestWithDefaults

`func NewUnexpandedDnsServerTestWithDefaults() *UnexpandedDnsServerTest`

NewUnexpandedDnsServerTestWithDefaults instantiates a new UnexpandedDnsServerTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *UnexpandedDnsServerTest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *UnexpandedDnsServerTest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *UnexpandedDnsServerTest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.


### GetAlertsEnabled

`func (o *UnexpandedDnsServerTest) GetAlertsEnabled() bool`

GetAlertsEnabled returns the AlertsEnabled field if non-nil, zero value otherwise.

### GetAlertsEnabledOk

`func (o *UnexpandedDnsServerTest) GetAlertsEnabledOk() (*bool, bool)`

GetAlertsEnabledOk returns a tuple with the AlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertsEnabled

`func (o *UnexpandedDnsServerTest) SetAlertsEnabled(v bool)`

SetAlertsEnabled sets AlertsEnabled field to given value.

### HasAlertsEnabled

`func (o *UnexpandedDnsServerTest) HasAlertsEnabled() bool`

HasAlertsEnabled returns a boolean if a field has been set.


### GetEnabled

`func (o *UnexpandedDnsServerTest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UnexpandedDnsServerTest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UnexpandedDnsServerTest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UnexpandedDnsServerTest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetCreatedBy

`func (o *UnexpandedDnsServerTest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *UnexpandedDnsServerTest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *UnexpandedDnsServerTest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *UnexpandedDnsServerTest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *UnexpandedDnsServerTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *UnexpandedDnsServerTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *UnexpandedDnsServerTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *UnexpandedDnsServerTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *UnexpandedDnsServerTest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UnexpandedDnsServerTest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UnexpandedDnsServerTest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UnexpandedDnsServerTest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *UnexpandedDnsServerTest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *UnexpandedDnsServerTest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *UnexpandedDnsServerTest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *UnexpandedDnsServerTest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *UnexpandedDnsServerTest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *UnexpandedDnsServerTest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *UnexpandedDnsServerTest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *UnexpandedDnsServerTest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *UnexpandedDnsServerTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *UnexpandedDnsServerTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *UnexpandedDnsServerTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *UnexpandedDnsServerTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *UnexpandedDnsServerTest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *UnexpandedDnsServerTest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *UnexpandedDnsServerTest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *UnexpandedDnsServerTest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *UnexpandedDnsServerTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *UnexpandedDnsServerTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *UnexpandedDnsServerTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *UnexpandedDnsServerTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *UnexpandedDnsServerTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *UnexpandedDnsServerTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *UnexpandedDnsServerTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *UnexpandedDnsServerTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *UnexpandedDnsServerTest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UnexpandedDnsServerTest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UnexpandedDnsServerTest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *UnexpandedDnsServerTest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *UnexpandedDnsServerTest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *UnexpandedDnsServerTest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *UnexpandedDnsServerTest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *UnexpandedDnsServerTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetBandwidthMeasurements

`func (o *UnexpandedDnsServerTest) GetBandwidthMeasurements() bool`

GetBandwidthMeasurements returns the BandwidthMeasurements field if non-nil, zero value otherwise.

### GetBandwidthMeasurementsOk

`func (o *UnexpandedDnsServerTest) GetBandwidthMeasurementsOk() (*bool, bool)`

GetBandwidthMeasurementsOk returns a tuple with the BandwidthMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthMeasurements

`func (o *UnexpandedDnsServerTest) SetBandwidthMeasurements(v bool)`

SetBandwidthMeasurements sets BandwidthMeasurements field to given value.

### HasBandwidthMeasurements

`func (o *UnexpandedDnsServerTest) HasBandwidthMeasurements() bool`

HasBandwidthMeasurements returns a boolean if a field has been set.


### GetDnsServers

`func (o *UnexpandedDnsServerTest) GetDnsServers() []TestDnsServer`

GetDnsServers returns the DnsServers field if non-nil, zero value otherwise.

### GetDnsServersOk

`func (o *UnexpandedDnsServerTest) GetDnsServersOk() ([]TestDnsServer, bool)`

GetDnsServersOk returns a tuple with the DnsServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServers

`func (o *UnexpandedDnsServerTest) SetDnsServers(v []TestDnsServer)`

SetDnsServers sets DnsServers field to given value.


### GetDnsTransportProtocol

`func (o *UnexpandedDnsServerTest) GetDnsTransportProtocol() TestDnsTransportProtocol`

GetDnsTransportProtocol returns the DnsTransportProtocol field if non-nil, zero value otherwise.

### GetDnsTransportProtocolOk

`func (o *UnexpandedDnsServerTest) GetDnsTransportProtocolOk() (*TestDnsTransportProtocol, bool)`

GetDnsTransportProtocolOk returns a tuple with the DnsTransportProtocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTransportProtocol

`func (o *UnexpandedDnsServerTest) SetDnsTransportProtocol(v TestDnsTransportProtocol)`

SetDnsTransportProtocol sets DnsTransportProtocol field to given value.

### HasDnsTransportProtocol

`func (o *UnexpandedDnsServerTest) HasDnsTransportProtocol() bool`

HasDnsTransportProtocol returns a boolean if a field has been set.


### GetDomain

`func (o *UnexpandedDnsServerTest) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *UnexpandedDnsServerTest) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *UnexpandedDnsServerTest) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetMtuMeasurements

`func (o *UnexpandedDnsServerTest) GetMtuMeasurements() bool`

GetMtuMeasurements returns the MtuMeasurements field if non-nil, zero value otherwise.

### GetMtuMeasurementsOk

`func (o *UnexpandedDnsServerTest) GetMtuMeasurementsOk() (*bool, bool)`

GetMtuMeasurementsOk returns a tuple with the MtuMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMtuMeasurements

`func (o *UnexpandedDnsServerTest) SetMtuMeasurements(v bool)`

SetMtuMeasurements sets MtuMeasurements field to given value.

### HasMtuMeasurements

`func (o *UnexpandedDnsServerTest) HasMtuMeasurements() bool`

HasMtuMeasurements returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *UnexpandedDnsServerTest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *UnexpandedDnsServerTest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *UnexpandedDnsServerTest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *UnexpandedDnsServerTest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *UnexpandedDnsServerTest) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *UnexpandedDnsServerTest) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *UnexpandedDnsServerTest) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *UnexpandedDnsServerTest) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *UnexpandedDnsServerTest) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *UnexpandedDnsServerTest) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *UnexpandedDnsServerTest) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *UnexpandedDnsServerTest) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetProbeMode

`func (o *UnexpandedDnsServerTest) GetProbeMode() TestProbeMode`

GetProbeMode returns the ProbeMode field if non-nil, zero value otherwise.

### GetProbeModeOk

`func (o *UnexpandedDnsServerTest) GetProbeModeOk() (*TestProbeMode, bool)`

GetProbeModeOk returns a tuple with the ProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeMode

`func (o *UnexpandedDnsServerTest) SetProbeMode(v TestProbeMode)`

SetProbeMode sets ProbeMode field to given value.

### HasProbeMode

`func (o *UnexpandedDnsServerTest) HasProbeMode() bool`

HasProbeMode returns a boolean if a field has been set.


### GetProtocol

`func (o *UnexpandedDnsServerTest) GetProtocol() TestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *UnexpandedDnsServerTest) GetProtocolOk() (*TestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *UnexpandedDnsServerTest) SetProtocol(v TestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *UnexpandedDnsServerTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *UnexpandedDnsServerTest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *UnexpandedDnsServerTest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *UnexpandedDnsServerTest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *UnexpandedDnsServerTest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetRecursiveQueries

`func (o *UnexpandedDnsServerTest) GetRecursiveQueries() bool`

GetRecursiveQueries returns the RecursiveQueries field if non-nil, zero value otherwise.

### GetRecursiveQueriesOk

`func (o *UnexpandedDnsServerTest) GetRecursiveQueriesOk() (*bool, bool)`

GetRecursiveQueriesOk returns a tuple with the RecursiveQueries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecursiveQueries

`func (o *UnexpandedDnsServerTest) SetRecursiveQueries(v bool)`

SetRecursiveQueries sets RecursiveQueries field to given value.

### HasRecursiveQueries

`func (o *UnexpandedDnsServerTest) HasRecursiveQueries() bool`

HasRecursiveQueries returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *UnexpandedDnsServerTest) GetIpv6Policy() TestIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *UnexpandedDnsServerTest) GetIpv6PolicyOk() (*TestIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *UnexpandedDnsServerTest) SetIpv6Policy(v TestIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *UnexpandedDnsServerTest) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetFixedPacketRate

`func (o *UnexpandedDnsServerTest) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *UnexpandedDnsServerTest) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *UnexpandedDnsServerTest) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *UnexpandedDnsServerTest) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetDnsQueryClass

`func (o *UnexpandedDnsServerTest) GetDnsQueryClass() DnsQueryClass`

GetDnsQueryClass returns the DnsQueryClass field if non-nil, zero value otherwise.

### GetDnsQueryClassOk

`func (o *UnexpandedDnsServerTest) GetDnsQueryClassOk() (*DnsQueryClass, bool)`

GetDnsQueryClassOk returns a tuple with the DnsQueryClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsQueryClass

`func (o *UnexpandedDnsServerTest) SetDnsQueryClass(v DnsQueryClass)`

SetDnsQueryClass sets DnsQueryClass field to given value.

### HasDnsQueryClass

`func (o *UnexpandedDnsServerTest) HasDnsQueryClass() bool`

HasDnsQueryClass returns a boolean if a field has been set.


### GetBgpMeasurements

`func (o *UnexpandedDnsServerTest) GetBgpMeasurements() bool`

GetBgpMeasurements returns the BgpMeasurements field if non-nil, zero value otherwise.

### GetBgpMeasurementsOk

`func (o *UnexpandedDnsServerTest) GetBgpMeasurementsOk() (*bool, bool)`

GetBgpMeasurementsOk returns a tuple with the BgpMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBgpMeasurements

`func (o *UnexpandedDnsServerTest) SetBgpMeasurements(v bool)`

SetBgpMeasurements sets BgpMeasurements field to given value.

### HasBgpMeasurements

`func (o *UnexpandedDnsServerTest) HasBgpMeasurements() bool`

HasBgpMeasurements returns a boolean if a field has been set.


### GetUsePublicBgp

`func (o *UnexpandedDnsServerTest) GetUsePublicBgp() bool`

GetUsePublicBgp returns the UsePublicBgp field if non-nil, zero value otherwise.

### GetUsePublicBgpOk

`func (o *UnexpandedDnsServerTest) GetUsePublicBgpOk() (*bool, bool)`

GetUsePublicBgpOk returns a tuple with the UsePublicBgp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsePublicBgp

`func (o *UnexpandedDnsServerTest) SetUsePublicBgp(v bool)`

SetUsePublicBgp sets UsePublicBgp field to given value.

### HasUsePublicBgp

`func (o *UnexpandedDnsServerTest) HasUsePublicBgp() bool`

HasUsePublicBgp returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


