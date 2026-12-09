# RealUserEndpointTestBase

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**Committed** | Pointer to **time.Time** | UTC date when endpoint real user test was committed to the controller (ISO date-time format). | [optional] [readonly] 
**Date** | Pointer to **time.Time** | UTC date when endpoint real user test took place (ISO date-time format). | [optional] [readonly] 
**ExperienceScore** | Pointer to **float64** | Score rating a user’s experience when loading a particular page, from 0 (the worst) to 1 (the best). [More details](https://docs.thousandeyes.com/product-documentation/end-user-monitoring/viewing-data/endpoint-agent-views-reference#user-experience-score). | [optional] [readonly] 
**NumberOfPages** | Pointer to **int32** | Number of web pages visited on target website. | [optional] [readonly] 
**OrganizationName** | Pointer to **string** | Name of the AS organization &#x60;sourceAddress&#x60; belongs to. | [optional] [readonly] 
**Port** | Pointer to **int32** | Port used to visit target website. | [optional] [readonly] 
**Protocol** | Pointer to **string** | Protocol used to visit target website. | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round. | [optional] [readonly] 
**SourceAddress** | Pointer to **string** | Public IP address of the endpoint agent during the session. | [optional] [readonly] 
**Id** | Pointer to **string** | Endpoint real user test ID. Each endpoint real user test occurrence has a unique ID. | [optional] [readonly] 
**VisitedSite** | Pointer to **string** | Domain used to visit target website. | [optional] [readonly] 

## Methods

### NewRealUserEndpointTestBase

`func NewRealUserEndpointTestBase() *RealUserEndpointTestBase`

NewRealUserEndpointTestBase instantiates a new RealUserEndpointTestBase object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestBaseWithDefaults

`func NewRealUserEndpointTestBaseWithDefaults() *RealUserEndpointTestBase`

NewRealUserEndpointTestBaseWithDefaults instantiates a new RealUserEndpointTestBase object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *RealUserEndpointTestBase) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *RealUserEndpointTestBase) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *RealUserEndpointTestBase) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *RealUserEndpointTestBase) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetCommitted

`func (o *RealUserEndpointTestBase) GetCommitted() time.Time`

GetCommitted returns the Committed field if non-nil, zero value otherwise.

### GetCommittedOk

`func (o *RealUserEndpointTestBase) GetCommittedOk() (*time.Time, bool)`

GetCommittedOk returns a tuple with the Committed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitted

`func (o *RealUserEndpointTestBase) SetCommitted(v time.Time)`

SetCommitted sets Committed field to given value.

### HasCommitted

`func (o *RealUserEndpointTestBase) HasCommitted() bool`

HasCommitted returns a boolean if a field has been set.


### GetDate

`func (o *RealUserEndpointTestBase) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *RealUserEndpointTestBase) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *RealUserEndpointTestBase) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *RealUserEndpointTestBase) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetExperienceScore

`func (o *RealUserEndpointTestBase) GetExperienceScore() float64`

GetExperienceScore returns the ExperienceScore field if non-nil, zero value otherwise.

### GetExperienceScoreOk

`func (o *RealUserEndpointTestBase) GetExperienceScoreOk() (*float64, bool)`

GetExperienceScoreOk returns a tuple with the ExperienceScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExperienceScore

`func (o *RealUserEndpointTestBase) SetExperienceScore(v float64)`

SetExperienceScore sets ExperienceScore field to given value.

### HasExperienceScore

`func (o *RealUserEndpointTestBase) HasExperienceScore() bool`

HasExperienceScore returns a boolean if a field has been set.


### GetNumberOfPages

`func (o *RealUserEndpointTestBase) GetNumberOfPages() int32`

GetNumberOfPages returns the NumberOfPages field if non-nil, zero value otherwise.

### GetNumberOfPagesOk

`func (o *RealUserEndpointTestBase) GetNumberOfPagesOk() (*int32, bool)`

GetNumberOfPagesOk returns a tuple with the NumberOfPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfPages

`func (o *RealUserEndpointTestBase) SetNumberOfPages(v int32)`

SetNumberOfPages sets NumberOfPages field to given value.

### HasNumberOfPages

`func (o *RealUserEndpointTestBase) HasNumberOfPages() bool`

HasNumberOfPages returns a boolean if a field has been set.


### GetOrganizationName

`func (o *RealUserEndpointTestBase) GetOrganizationName() string`

GetOrganizationName returns the OrganizationName field if non-nil, zero value otherwise.

### GetOrganizationNameOk

`func (o *RealUserEndpointTestBase) GetOrganizationNameOk() (*string, bool)`

GetOrganizationNameOk returns a tuple with the OrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationName

`func (o *RealUserEndpointTestBase) SetOrganizationName(v string)`

SetOrganizationName sets OrganizationName field to given value.

### HasOrganizationName

`func (o *RealUserEndpointTestBase) HasOrganizationName() bool`

HasOrganizationName returns a boolean if a field has been set.


### GetPort

`func (o *RealUserEndpointTestBase) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *RealUserEndpointTestBase) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *RealUserEndpointTestBase) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *RealUserEndpointTestBase) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetProtocol

`func (o *RealUserEndpointTestBase) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *RealUserEndpointTestBase) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *RealUserEndpointTestBase) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *RealUserEndpointTestBase) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetRoundId

`func (o *RealUserEndpointTestBase) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *RealUserEndpointTestBase) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *RealUserEndpointTestBase) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *RealUserEndpointTestBase) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetSourceAddress

`func (o *RealUserEndpointTestBase) GetSourceAddress() string`

GetSourceAddress returns the SourceAddress field if non-nil, zero value otherwise.

### GetSourceAddressOk

`func (o *RealUserEndpointTestBase) GetSourceAddressOk() (*string, bool)`

GetSourceAddressOk returns a tuple with the SourceAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceAddress

`func (o *RealUserEndpointTestBase) SetSourceAddress(v string)`

SetSourceAddress sets SourceAddress field to given value.

### HasSourceAddress

`func (o *RealUserEndpointTestBase) HasSourceAddress() bool`

HasSourceAddress returns a boolean if a field has been set.


### GetId

`func (o *RealUserEndpointTestBase) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RealUserEndpointTestBase) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RealUserEndpointTestBase) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RealUserEndpointTestBase) HasId() bool`

HasId returns a boolean if a field has been set.


### GetVisitedSite

`func (o *RealUserEndpointTestBase) GetVisitedSite() string`

GetVisitedSite returns the VisitedSite field if non-nil, zero value otherwise.

### GetVisitedSiteOk

`func (o *RealUserEndpointTestBase) GetVisitedSiteOk() (*string, bool)`

GetVisitedSiteOk returns a tuple with the VisitedSite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitedSite

`func (o *RealUserEndpointTestBase) SetVisitedSite(v string)`

SetVisitedSite sets VisitedSite field to given value.

### HasVisitedSite

`func (o *RealUserEndpointTestBase) HasVisitedSite() bool`

HasVisitedSite returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


