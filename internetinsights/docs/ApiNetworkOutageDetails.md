# ApiNetworkOutageDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The ID of the outage. | [optional] 
**ProviderName** | Pointer to **string** | The name of the affected provider. | [optional] 
**ProviderType** | Pointer to **string** | The type of the affected provider. | [optional] 
**NetworkName** | Pointer to **string** | The affected network. | [optional] 
**Asn** | Pointer to **int32** | ASN number | [optional] 
**StartDate** | Pointer to **string** | Date and time when the outage started. | [optional] 
**StartRoundId** | Pointer to **int64** | Epoch time (seconds) when the outage started. | [optional] 
**EndDate** | Pointer to **string** | Date and time when the outage ended. | [optional] 
**EndRoundId** | Pointer to **int64** | Epoch time (seconds) when the outage ended. | [optional] 
**Duration** | Pointer to **int64** | Duration of the outage in seconds. | [optional] 
**AffectedTests** | Pointer to [**[]InternetInsightsApiAffectedTest**](InternetInsightsApiAffectedTest.md) | List of affected tests. | [optional] 
**AffectedDomains** | Pointer to **[]string** | List of affected domains. | [optional] 
**AffectedAgents** | Pointer to [**[]InternetInsightsApiAffectedAgent**](InternetInsightsApiAffectedAgent.md) | List of affected agents. | [optional] 
**AffectedLocations** | Pointer to [**[]ApiNetworkOutageAffectedLocation**](ApiNetworkOutageAffectedLocation.md) | List of affected locations. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiNetworkOutageDetails

`func NewApiNetworkOutageDetails() *ApiNetworkOutageDetails`

NewApiNetworkOutageDetails instantiates a new ApiNetworkOutageDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiNetworkOutageDetailsWithDefaults

`func NewApiNetworkOutageDetailsWithDefaults() *ApiNetworkOutageDetails`

NewApiNetworkOutageDetailsWithDefaults instantiates a new ApiNetworkOutageDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiNetworkOutageDetails) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiNetworkOutageDetails) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiNetworkOutageDetails) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiNetworkOutageDetails) HasId() bool`

HasId returns a boolean if a field has been set.


### GetProviderName

`func (o *ApiNetworkOutageDetails) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *ApiNetworkOutageDetails) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *ApiNetworkOutageDetails) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *ApiNetworkOutageDetails) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.


### GetProviderType

`func (o *ApiNetworkOutageDetails) GetProviderType() string`

GetProviderType returns the ProviderType field if non-nil, zero value otherwise.

### GetProviderTypeOk

`func (o *ApiNetworkOutageDetails) GetProviderTypeOk() (*string, bool)`

GetProviderTypeOk returns a tuple with the ProviderType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderType

`func (o *ApiNetworkOutageDetails) SetProviderType(v string)`

SetProviderType sets ProviderType field to given value.

### HasProviderType

`func (o *ApiNetworkOutageDetails) HasProviderType() bool`

HasProviderType returns a boolean if a field has been set.


### GetNetworkName

`func (o *ApiNetworkOutageDetails) GetNetworkName() string`

GetNetworkName returns the NetworkName field if non-nil, zero value otherwise.

### GetNetworkNameOk

`func (o *ApiNetworkOutageDetails) GetNetworkNameOk() (*string, bool)`

GetNetworkNameOk returns a tuple with the NetworkName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkName

`func (o *ApiNetworkOutageDetails) SetNetworkName(v string)`

SetNetworkName sets NetworkName field to given value.

### HasNetworkName

`func (o *ApiNetworkOutageDetails) HasNetworkName() bool`

HasNetworkName returns a boolean if a field has been set.


### GetAsn

`func (o *ApiNetworkOutageDetails) GetAsn() int32`

GetAsn returns the Asn field if non-nil, zero value otherwise.

### GetAsnOk

`func (o *ApiNetworkOutageDetails) GetAsnOk() (*int32, bool)`

GetAsnOk returns a tuple with the Asn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsn

`func (o *ApiNetworkOutageDetails) SetAsn(v int32)`

SetAsn sets Asn field to given value.

### HasAsn

`func (o *ApiNetworkOutageDetails) HasAsn() bool`

HasAsn returns a boolean if a field has been set.


### GetStartDate

`func (o *ApiNetworkOutageDetails) GetStartDate() string`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *ApiNetworkOutageDetails) GetStartDateOk() (*string, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *ApiNetworkOutageDetails) SetStartDate(v string)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *ApiNetworkOutageDetails) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetStartRoundId

`func (o *ApiNetworkOutageDetails) GetStartRoundId() int64`

GetStartRoundId returns the StartRoundId field if non-nil, zero value otherwise.

### GetStartRoundIdOk

`func (o *ApiNetworkOutageDetails) GetStartRoundIdOk() (*int64, bool)`

GetStartRoundIdOk returns a tuple with the StartRoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartRoundId

`func (o *ApiNetworkOutageDetails) SetStartRoundId(v int64)`

SetStartRoundId sets StartRoundId field to given value.

### HasStartRoundId

`func (o *ApiNetworkOutageDetails) HasStartRoundId() bool`

HasStartRoundId returns a boolean if a field has been set.


### GetEndDate

`func (o *ApiNetworkOutageDetails) GetEndDate() string`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ApiNetworkOutageDetails) GetEndDateOk() (*string, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ApiNetworkOutageDetails) SetEndDate(v string)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ApiNetworkOutageDetails) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetEndRoundId

`func (o *ApiNetworkOutageDetails) GetEndRoundId() int64`

GetEndRoundId returns the EndRoundId field if non-nil, zero value otherwise.

### GetEndRoundIdOk

`func (o *ApiNetworkOutageDetails) GetEndRoundIdOk() (*int64, bool)`

GetEndRoundIdOk returns a tuple with the EndRoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRoundId

`func (o *ApiNetworkOutageDetails) SetEndRoundId(v int64)`

SetEndRoundId sets EndRoundId field to given value.

### HasEndRoundId

`func (o *ApiNetworkOutageDetails) HasEndRoundId() bool`

HasEndRoundId returns a boolean if a field has been set.


### GetDuration

`func (o *ApiNetworkOutageDetails) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *ApiNetworkOutageDetails) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *ApiNetworkOutageDetails) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *ApiNetworkOutageDetails) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetAffectedTests

`func (o *ApiNetworkOutageDetails) GetAffectedTests() []InternetInsightsApiAffectedTest`

GetAffectedTests returns the AffectedTests field if non-nil, zero value otherwise.

### GetAffectedTestsOk

`func (o *ApiNetworkOutageDetails) GetAffectedTestsOk() ([]InternetInsightsApiAffectedTest, bool)`

GetAffectedTestsOk returns a tuple with the AffectedTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTests

`func (o *ApiNetworkOutageDetails) SetAffectedTests(v []InternetInsightsApiAffectedTest)`

SetAffectedTests sets AffectedTests field to given value.

### HasAffectedTests

`func (o *ApiNetworkOutageDetails) HasAffectedTests() bool`

HasAffectedTests returns a boolean if a field has been set.


### GetAffectedDomains

`func (o *ApiNetworkOutageDetails) GetAffectedDomains() []string`

GetAffectedDomains returns the AffectedDomains field if non-nil, zero value otherwise.

### GetAffectedDomainsOk

`func (o *ApiNetworkOutageDetails) GetAffectedDomainsOk() ([]string, bool)`

GetAffectedDomainsOk returns a tuple with the AffectedDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedDomains

`func (o *ApiNetworkOutageDetails) SetAffectedDomains(v []string)`

SetAffectedDomains sets AffectedDomains field to given value.

### HasAffectedDomains

`func (o *ApiNetworkOutageDetails) HasAffectedDomains() bool`

HasAffectedDomains returns a boolean if a field has been set.


### GetAffectedAgents

`func (o *ApiNetworkOutageDetails) GetAffectedAgents() []InternetInsightsApiAffectedAgent`

GetAffectedAgents returns the AffectedAgents field if non-nil, zero value otherwise.

### GetAffectedAgentsOk

`func (o *ApiNetworkOutageDetails) GetAffectedAgentsOk() ([]InternetInsightsApiAffectedAgent, bool)`

GetAffectedAgentsOk returns a tuple with the AffectedAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedAgents

`func (o *ApiNetworkOutageDetails) SetAffectedAgents(v []InternetInsightsApiAffectedAgent)`

SetAffectedAgents sets AffectedAgents field to given value.

### HasAffectedAgents

`func (o *ApiNetworkOutageDetails) HasAffectedAgents() bool`

HasAffectedAgents returns a boolean if a field has been set.


### GetAffectedLocations

`func (o *ApiNetworkOutageDetails) GetAffectedLocations() []ApiNetworkOutageAffectedLocation`

GetAffectedLocations returns the AffectedLocations field if non-nil, zero value otherwise.

### GetAffectedLocationsOk

`func (o *ApiNetworkOutageDetails) GetAffectedLocationsOk() ([]ApiNetworkOutageAffectedLocation, bool)`

GetAffectedLocationsOk returns a tuple with the AffectedLocations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedLocations

`func (o *ApiNetworkOutageDetails) SetAffectedLocations(v []ApiNetworkOutageAffectedLocation)`

SetAffectedLocations sets AffectedLocations field to given value.

### HasAffectedLocations

`func (o *ApiNetworkOutageDetails) HasAffectedLocations() bool`

HasAffectedLocations returns a boolean if a field has been set.


### GetLinks

`func (o *ApiNetworkOutageDetails) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiNetworkOutageDetails) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiNetworkOutageDetails) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiNetworkOutageDetails) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


