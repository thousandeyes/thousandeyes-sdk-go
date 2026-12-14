# ApiApplicationOutageDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The ID of the outage. | [optional] 
**ProviderName** | Pointer to **string** | The name of the affected provider. | [optional] 
**ProviderType** | Pointer to **string** | The type of the affected provider. | [optional] 
**ApplicationName** | Pointer to **string** | The name of the affected application. | [optional] 
**StartDate** | Pointer to **string** | Date and time when the outage started. | [optional] 
**StartRoundId** | Pointer to **int64** | Epoch time (seconds) when the outage started. | [optional] 
**EndDate** | Pointer to **string** | Date and time when the outage ended. | [optional] 
**EndRoundId** | Pointer to **int64** | Epoch time (seconds) when the outage ended. | [optional] 
**Duration** | Pointer to **int64** | Duration of the outage in seconds. | [optional] 
**AffectedTests** | Pointer to [**[]InternetInsightsApiAffectedTest**](InternetInsightsApiAffectedTest.md) | List of affected tests. | [optional] 
**AffectedDomains** | Pointer to **[]string** | List of affected domains. | [optional] 
**AffectedAgents** | Pointer to [**[]InternetInsightsApiAffectedAgent**](InternetInsightsApiAffectedAgent.md) | List of affected agents. | [optional] 
**Errors** | Pointer to **[]string** | List of errors. | [optional] 
**AffectedLocations** | Pointer to [**[]ApiApplicationOutageAffectedLocation**](ApiApplicationOutageAffectedLocation.md) | List of affected locations. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiApplicationOutageDetails

`func NewApiApplicationOutageDetails() *ApiApplicationOutageDetails`

NewApiApplicationOutageDetails instantiates a new ApiApplicationOutageDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiApplicationOutageDetailsWithDefaults

`func NewApiApplicationOutageDetailsWithDefaults() *ApiApplicationOutageDetails`

NewApiApplicationOutageDetailsWithDefaults instantiates a new ApiApplicationOutageDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiApplicationOutageDetails) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiApplicationOutageDetails) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiApplicationOutageDetails) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiApplicationOutageDetails) HasId() bool`

HasId returns a boolean if a field has been set.


### GetProviderName

`func (o *ApiApplicationOutageDetails) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *ApiApplicationOutageDetails) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *ApiApplicationOutageDetails) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *ApiApplicationOutageDetails) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.


### GetProviderType

`func (o *ApiApplicationOutageDetails) GetProviderType() string`

GetProviderType returns the ProviderType field if non-nil, zero value otherwise.

### GetProviderTypeOk

`func (o *ApiApplicationOutageDetails) GetProviderTypeOk() (*string, bool)`

GetProviderTypeOk returns a tuple with the ProviderType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderType

`func (o *ApiApplicationOutageDetails) SetProviderType(v string)`

SetProviderType sets ProviderType field to given value.

### HasProviderType

`func (o *ApiApplicationOutageDetails) HasProviderType() bool`

HasProviderType returns a boolean if a field has been set.


### GetApplicationName

`func (o *ApiApplicationOutageDetails) GetApplicationName() string`

GetApplicationName returns the ApplicationName field if non-nil, zero value otherwise.

### GetApplicationNameOk

`func (o *ApiApplicationOutageDetails) GetApplicationNameOk() (*string, bool)`

GetApplicationNameOk returns a tuple with the ApplicationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplicationName

`func (o *ApiApplicationOutageDetails) SetApplicationName(v string)`

SetApplicationName sets ApplicationName field to given value.

### HasApplicationName

`func (o *ApiApplicationOutageDetails) HasApplicationName() bool`

HasApplicationName returns a boolean if a field has been set.


### GetStartDate

`func (o *ApiApplicationOutageDetails) GetStartDate() string`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *ApiApplicationOutageDetails) GetStartDateOk() (*string, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *ApiApplicationOutageDetails) SetStartDate(v string)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *ApiApplicationOutageDetails) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetStartRoundId

`func (o *ApiApplicationOutageDetails) GetStartRoundId() int64`

GetStartRoundId returns the StartRoundId field if non-nil, zero value otherwise.

### GetStartRoundIdOk

`func (o *ApiApplicationOutageDetails) GetStartRoundIdOk() (*int64, bool)`

GetStartRoundIdOk returns a tuple with the StartRoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartRoundId

`func (o *ApiApplicationOutageDetails) SetStartRoundId(v int64)`

SetStartRoundId sets StartRoundId field to given value.

### HasStartRoundId

`func (o *ApiApplicationOutageDetails) HasStartRoundId() bool`

HasStartRoundId returns a boolean if a field has been set.


### GetEndDate

`func (o *ApiApplicationOutageDetails) GetEndDate() string`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ApiApplicationOutageDetails) GetEndDateOk() (*string, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ApiApplicationOutageDetails) SetEndDate(v string)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ApiApplicationOutageDetails) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetEndRoundId

`func (o *ApiApplicationOutageDetails) GetEndRoundId() int64`

GetEndRoundId returns the EndRoundId field if non-nil, zero value otherwise.

### GetEndRoundIdOk

`func (o *ApiApplicationOutageDetails) GetEndRoundIdOk() (*int64, bool)`

GetEndRoundIdOk returns a tuple with the EndRoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRoundId

`func (o *ApiApplicationOutageDetails) SetEndRoundId(v int64)`

SetEndRoundId sets EndRoundId field to given value.

### HasEndRoundId

`func (o *ApiApplicationOutageDetails) HasEndRoundId() bool`

HasEndRoundId returns a boolean if a field has been set.


### GetDuration

`func (o *ApiApplicationOutageDetails) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *ApiApplicationOutageDetails) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *ApiApplicationOutageDetails) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *ApiApplicationOutageDetails) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetAffectedTests

`func (o *ApiApplicationOutageDetails) GetAffectedTests() []InternetInsightsApiAffectedTest`

GetAffectedTests returns the AffectedTests field if non-nil, zero value otherwise.

### GetAffectedTestsOk

`func (o *ApiApplicationOutageDetails) GetAffectedTestsOk() ([]InternetInsightsApiAffectedTest, bool)`

GetAffectedTestsOk returns a tuple with the AffectedTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTests

`func (o *ApiApplicationOutageDetails) SetAffectedTests(v []InternetInsightsApiAffectedTest)`

SetAffectedTests sets AffectedTests field to given value.

### HasAffectedTests

`func (o *ApiApplicationOutageDetails) HasAffectedTests() bool`

HasAffectedTests returns a boolean if a field has been set.


### GetAffectedDomains

`func (o *ApiApplicationOutageDetails) GetAffectedDomains() []string`

GetAffectedDomains returns the AffectedDomains field if non-nil, zero value otherwise.

### GetAffectedDomainsOk

`func (o *ApiApplicationOutageDetails) GetAffectedDomainsOk() ([]string, bool)`

GetAffectedDomainsOk returns a tuple with the AffectedDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedDomains

`func (o *ApiApplicationOutageDetails) SetAffectedDomains(v []string)`

SetAffectedDomains sets AffectedDomains field to given value.

### HasAffectedDomains

`func (o *ApiApplicationOutageDetails) HasAffectedDomains() bool`

HasAffectedDomains returns a boolean if a field has been set.


### GetAffectedAgents

`func (o *ApiApplicationOutageDetails) GetAffectedAgents() []InternetInsightsApiAffectedAgent`

GetAffectedAgents returns the AffectedAgents field if non-nil, zero value otherwise.

### GetAffectedAgentsOk

`func (o *ApiApplicationOutageDetails) GetAffectedAgentsOk() ([]InternetInsightsApiAffectedAgent, bool)`

GetAffectedAgentsOk returns a tuple with the AffectedAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedAgents

`func (o *ApiApplicationOutageDetails) SetAffectedAgents(v []InternetInsightsApiAffectedAgent)`

SetAffectedAgents sets AffectedAgents field to given value.

### HasAffectedAgents

`func (o *ApiApplicationOutageDetails) HasAffectedAgents() bool`

HasAffectedAgents returns a boolean if a field has been set.


### GetErrors

`func (o *ApiApplicationOutageDetails) GetErrors() []string`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *ApiApplicationOutageDetails) GetErrorsOk() ([]string, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *ApiApplicationOutageDetails) SetErrors(v []string)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *ApiApplicationOutageDetails) HasErrors() bool`

HasErrors returns a boolean if a field has been set.


### GetAffectedLocations

`func (o *ApiApplicationOutageDetails) GetAffectedLocations() []ApiApplicationOutageAffectedLocation`

GetAffectedLocations returns the AffectedLocations field if non-nil, zero value otherwise.

### GetAffectedLocationsOk

`func (o *ApiApplicationOutageDetails) GetAffectedLocationsOk() ([]ApiApplicationOutageAffectedLocation, bool)`

GetAffectedLocationsOk returns a tuple with the AffectedLocations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedLocations

`func (o *ApiApplicationOutageDetails) SetAffectedLocations(v []ApiApplicationOutageAffectedLocation)`

SetAffectedLocations sets AffectedLocations field to given value.

### HasAffectedLocations

`func (o *ApiApplicationOutageDetails) HasAffectedLocations() bool`

HasAffectedLocations returns a boolean if a field has been set.


### GetLinks

`func (o *ApiApplicationOutageDetails) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiApplicationOutageDetails) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiApplicationOutageDetails) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiApplicationOutageDetails) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


