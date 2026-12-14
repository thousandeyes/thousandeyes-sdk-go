# ApiOutage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The ID of the outage. | [optional] 
**Type** | Pointer to **string** | The type of outage e.g. app. | [optional] 
**ProviderName** | Pointer to **string** | The name of the affected provider. | [optional] 
**ProviderType** | Pointer to **string** | The type of the affected provider. | [optional] 
**Name** | Pointer to **string** | The name of the affected application. | [optional] 
**StartDate** | Pointer to **string** | Date and time when the outage started. | [optional] 
**StartRoundId** | Pointer to **int64** | Epoch time (seconds) when the outage started. | [optional] 
**EndDate** | Pointer to **string** | Date and time when the outage ended. | [optional] 
**EndRoundId** | Pointer to **int64** | Epoch time (seconds) when the outage ended. | [optional] 
**Duration** | Pointer to **int64** | Duration of the outage (seconds) | [optional] 
**AffectedTestsCount** | Pointer to **int32** | The number of affected tests | [optional] 
**AffectedServersCount** | Pointer to **int32** | The number of affected servers | [optional] 
**AffectedLocationsCount** | Pointer to **int32** | The number of affected locations. | [optional] 
**AffectedInterfacesCount** | Pointer to **int32** | The number of affected interfaces. | [optional] 
**Asn** | Pointer to **int32** | ASN number. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiOutage

`func NewApiOutage() *ApiOutage`

NewApiOutage instantiates a new ApiOutage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiOutageWithDefaults

`func NewApiOutageWithDefaults() *ApiOutage`

NewApiOutageWithDefaults instantiates a new ApiOutage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiOutage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiOutage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiOutage) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiOutage) HasId() bool`

HasId returns a boolean if a field has been set.


### GetType

`func (o *ApiOutage) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiOutage) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiOutage) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ApiOutage) HasType() bool`

HasType returns a boolean if a field has been set.


### GetProviderName

`func (o *ApiOutage) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *ApiOutage) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *ApiOutage) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *ApiOutage) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.


### GetProviderType

`func (o *ApiOutage) GetProviderType() string`

GetProviderType returns the ProviderType field if non-nil, zero value otherwise.

### GetProviderTypeOk

`func (o *ApiOutage) GetProviderTypeOk() (*string, bool)`

GetProviderTypeOk returns a tuple with the ProviderType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderType

`func (o *ApiOutage) SetProviderType(v string)`

SetProviderType sets ProviderType field to given value.

### HasProviderType

`func (o *ApiOutage) HasProviderType() bool`

HasProviderType returns a boolean if a field has been set.


### GetName

`func (o *ApiOutage) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiOutage) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiOutage) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApiOutage) HasName() bool`

HasName returns a boolean if a field has been set.


### GetStartDate

`func (o *ApiOutage) GetStartDate() string`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *ApiOutage) GetStartDateOk() (*string, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *ApiOutage) SetStartDate(v string)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *ApiOutage) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetStartRoundId

`func (o *ApiOutage) GetStartRoundId() int64`

GetStartRoundId returns the StartRoundId field if non-nil, zero value otherwise.

### GetStartRoundIdOk

`func (o *ApiOutage) GetStartRoundIdOk() (*int64, bool)`

GetStartRoundIdOk returns a tuple with the StartRoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartRoundId

`func (o *ApiOutage) SetStartRoundId(v int64)`

SetStartRoundId sets StartRoundId field to given value.

### HasStartRoundId

`func (o *ApiOutage) HasStartRoundId() bool`

HasStartRoundId returns a boolean if a field has been set.


### GetEndDate

`func (o *ApiOutage) GetEndDate() string`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ApiOutage) GetEndDateOk() (*string, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ApiOutage) SetEndDate(v string)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ApiOutage) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetEndRoundId

`func (o *ApiOutage) GetEndRoundId() int64`

GetEndRoundId returns the EndRoundId field if non-nil, zero value otherwise.

### GetEndRoundIdOk

`func (o *ApiOutage) GetEndRoundIdOk() (*int64, bool)`

GetEndRoundIdOk returns a tuple with the EndRoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRoundId

`func (o *ApiOutage) SetEndRoundId(v int64)`

SetEndRoundId sets EndRoundId field to given value.

### HasEndRoundId

`func (o *ApiOutage) HasEndRoundId() bool`

HasEndRoundId returns a boolean if a field has been set.


### GetDuration

`func (o *ApiOutage) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *ApiOutage) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *ApiOutage) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *ApiOutage) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetAffectedTestsCount

`func (o *ApiOutage) GetAffectedTestsCount() int32`

GetAffectedTestsCount returns the AffectedTestsCount field if non-nil, zero value otherwise.

### GetAffectedTestsCountOk

`func (o *ApiOutage) GetAffectedTestsCountOk() (*int32, bool)`

GetAffectedTestsCountOk returns a tuple with the AffectedTestsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTestsCount

`func (o *ApiOutage) SetAffectedTestsCount(v int32)`

SetAffectedTestsCount sets AffectedTestsCount field to given value.

### HasAffectedTestsCount

`func (o *ApiOutage) HasAffectedTestsCount() bool`

HasAffectedTestsCount returns a boolean if a field has been set.


### GetAffectedServersCount

`func (o *ApiOutage) GetAffectedServersCount() int32`

GetAffectedServersCount returns the AffectedServersCount field if non-nil, zero value otherwise.

### GetAffectedServersCountOk

`func (o *ApiOutage) GetAffectedServersCountOk() (*int32, bool)`

GetAffectedServersCountOk returns a tuple with the AffectedServersCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedServersCount

`func (o *ApiOutage) SetAffectedServersCount(v int32)`

SetAffectedServersCount sets AffectedServersCount field to given value.

### HasAffectedServersCount

`func (o *ApiOutage) HasAffectedServersCount() bool`

HasAffectedServersCount returns a boolean if a field has been set.


### GetAffectedLocationsCount

`func (o *ApiOutage) GetAffectedLocationsCount() int32`

GetAffectedLocationsCount returns the AffectedLocationsCount field if non-nil, zero value otherwise.

### GetAffectedLocationsCountOk

`func (o *ApiOutage) GetAffectedLocationsCountOk() (*int32, bool)`

GetAffectedLocationsCountOk returns a tuple with the AffectedLocationsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedLocationsCount

`func (o *ApiOutage) SetAffectedLocationsCount(v int32)`

SetAffectedLocationsCount sets AffectedLocationsCount field to given value.

### HasAffectedLocationsCount

`func (o *ApiOutage) HasAffectedLocationsCount() bool`

HasAffectedLocationsCount returns a boolean if a field has been set.


### GetAffectedInterfacesCount

`func (o *ApiOutage) GetAffectedInterfacesCount() int32`

GetAffectedInterfacesCount returns the AffectedInterfacesCount field if non-nil, zero value otherwise.

### GetAffectedInterfacesCountOk

`func (o *ApiOutage) GetAffectedInterfacesCountOk() (*int32, bool)`

GetAffectedInterfacesCountOk returns a tuple with the AffectedInterfacesCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedInterfacesCount

`func (o *ApiOutage) SetAffectedInterfacesCount(v int32)`

SetAffectedInterfacesCount sets AffectedInterfacesCount field to given value.

### HasAffectedInterfacesCount

`func (o *ApiOutage) HasAffectedInterfacesCount() bool`

HasAffectedInterfacesCount returns a boolean if a field has been set.


### GetAsn

`func (o *ApiOutage) GetAsn() int32`

GetAsn returns the Asn field if non-nil, zero value otherwise.

### GetAsnOk

`func (o *ApiOutage) GetAsnOk() (*int32, bool)`

GetAsnOk returns a tuple with the Asn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsn

`func (o *ApiOutage) SetAsn(v int32)`

SetAsn sets Asn field to given value.

### HasAsn

`func (o *ApiOutage) HasAsn() bool`

HasAsn returns a boolean if a field has been set.


### GetLinks

`func (o *ApiOutage) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiOutage) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiOutage) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiOutage) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


