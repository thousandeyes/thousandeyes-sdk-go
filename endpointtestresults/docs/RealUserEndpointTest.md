# RealUserEndpointTest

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
**PageId** | Pointer to **string** | Web page ID. The page ID is unique only within an endpoint real user test. | [optional] [readonly] 

## Methods

### NewRealUserEndpointTest

`func NewRealUserEndpointTest() *RealUserEndpointTest`

NewRealUserEndpointTest instantiates a new RealUserEndpointTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestWithDefaults

`func NewRealUserEndpointTestWithDefaults() *RealUserEndpointTest`

NewRealUserEndpointTestWithDefaults instantiates a new RealUserEndpointTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *RealUserEndpointTest) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *RealUserEndpointTest) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *RealUserEndpointTest) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *RealUserEndpointTest) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetCommitted

`func (o *RealUserEndpointTest) GetCommitted() time.Time`

GetCommitted returns the Committed field if non-nil, zero value otherwise.

### GetCommittedOk

`func (o *RealUserEndpointTest) GetCommittedOk() (*time.Time, bool)`

GetCommittedOk returns a tuple with the Committed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitted

`func (o *RealUserEndpointTest) SetCommitted(v time.Time)`

SetCommitted sets Committed field to given value.

### HasCommitted

`func (o *RealUserEndpointTest) HasCommitted() bool`

HasCommitted returns a boolean if a field has been set.


### GetDate

`func (o *RealUserEndpointTest) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *RealUserEndpointTest) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *RealUserEndpointTest) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *RealUserEndpointTest) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetExperienceScore

`func (o *RealUserEndpointTest) GetExperienceScore() float64`

GetExperienceScore returns the ExperienceScore field if non-nil, zero value otherwise.

### GetExperienceScoreOk

`func (o *RealUserEndpointTest) GetExperienceScoreOk() (*float64, bool)`

GetExperienceScoreOk returns a tuple with the ExperienceScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExperienceScore

`func (o *RealUserEndpointTest) SetExperienceScore(v float64)`

SetExperienceScore sets ExperienceScore field to given value.

### HasExperienceScore

`func (o *RealUserEndpointTest) HasExperienceScore() bool`

HasExperienceScore returns a boolean if a field has been set.


### GetNumberOfPages

`func (o *RealUserEndpointTest) GetNumberOfPages() int32`

GetNumberOfPages returns the NumberOfPages field if non-nil, zero value otherwise.

### GetNumberOfPagesOk

`func (o *RealUserEndpointTest) GetNumberOfPagesOk() (*int32, bool)`

GetNumberOfPagesOk returns a tuple with the NumberOfPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfPages

`func (o *RealUserEndpointTest) SetNumberOfPages(v int32)`

SetNumberOfPages sets NumberOfPages field to given value.

### HasNumberOfPages

`func (o *RealUserEndpointTest) HasNumberOfPages() bool`

HasNumberOfPages returns a boolean if a field has been set.


### GetOrganizationName

`func (o *RealUserEndpointTest) GetOrganizationName() string`

GetOrganizationName returns the OrganizationName field if non-nil, zero value otherwise.

### GetOrganizationNameOk

`func (o *RealUserEndpointTest) GetOrganizationNameOk() (*string, bool)`

GetOrganizationNameOk returns a tuple with the OrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationName

`func (o *RealUserEndpointTest) SetOrganizationName(v string)`

SetOrganizationName sets OrganizationName field to given value.

### HasOrganizationName

`func (o *RealUserEndpointTest) HasOrganizationName() bool`

HasOrganizationName returns a boolean if a field has been set.


### GetPort

`func (o *RealUserEndpointTest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *RealUserEndpointTest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *RealUserEndpointTest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *RealUserEndpointTest) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetProtocol

`func (o *RealUserEndpointTest) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *RealUserEndpointTest) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *RealUserEndpointTest) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *RealUserEndpointTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetRoundId

`func (o *RealUserEndpointTest) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *RealUserEndpointTest) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *RealUserEndpointTest) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *RealUserEndpointTest) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetSourceAddress

`func (o *RealUserEndpointTest) GetSourceAddress() string`

GetSourceAddress returns the SourceAddress field if non-nil, zero value otherwise.

### GetSourceAddressOk

`func (o *RealUserEndpointTest) GetSourceAddressOk() (*string, bool)`

GetSourceAddressOk returns a tuple with the SourceAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceAddress

`func (o *RealUserEndpointTest) SetSourceAddress(v string)`

SetSourceAddress sets SourceAddress field to given value.

### HasSourceAddress

`func (o *RealUserEndpointTest) HasSourceAddress() bool`

HasSourceAddress returns a boolean if a field has been set.


### GetId

`func (o *RealUserEndpointTest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RealUserEndpointTest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RealUserEndpointTest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RealUserEndpointTest) HasId() bool`

HasId returns a boolean if a field has been set.


### GetVisitedSite

`func (o *RealUserEndpointTest) GetVisitedSite() string`

GetVisitedSite returns the VisitedSite field if non-nil, zero value otherwise.

### GetVisitedSiteOk

`func (o *RealUserEndpointTest) GetVisitedSiteOk() (*string, bool)`

GetVisitedSiteOk returns a tuple with the VisitedSite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitedSite

`func (o *RealUserEndpointTest) SetVisitedSite(v string)`

SetVisitedSite sets VisitedSite field to given value.

### HasVisitedSite

`func (o *RealUserEndpointTest) HasVisitedSite() bool`

HasVisitedSite returns a boolean if a field has been set.


### GetPageId

`func (o *RealUserEndpointTest) GetPageId() string`

GetPageId returns the PageId field if non-nil, zero value otherwise.

### GetPageIdOk

`func (o *RealUserEndpointTest) GetPageIdOk() (*string, bool)`

GetPageIdOk returns a tuple with the PageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageId

`func (o *RealUserEndpointTest) SetPageId(v string)`

SetPageId sets PageId field to given value.

### HasPageId

`func (o *RealUserEndpointTest) HasPageId() bool`

HasPageId returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


