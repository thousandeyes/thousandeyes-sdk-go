# RealUserEndpointTestDetail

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
**Browser** | Pointer to [**EndpointBrowser**](EndpointBrowser.md) |  | [optional] 
**Coordinates** | Pointer to [**RealUserEndpointTestCoordinates**](RealUserEndpointTestCoordinates.md) |  | [optional] 
**Pages** | Pointer to [**[]RealUserEndpointTestPage**](RealUserEndpointTestPage.md) | Web site base domain visited during the session. | [optional] 
**Network** | Pointer to [**RealUserEndpointTestNetwork**](RealUserEndpointTestNetwork.md) |  | [optional] 

## Methods

### NewRealUserEndpointTestDetail

`func NewRealUserEndpointTestDetail() *RealUserEndpointTestDetail`

NewRealUserEndpointTestDetail instantiates a new RealUserEndpointTestDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestDetailWithDefaults

`func NewRealUserEndpointTestDetailWithDefaults() *RealUserEndpointTestDetail`

NewRealUserEndpointTestDetailWithDefaults instantiates a new RealUserEndpointTestDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *RealUserEndpointTestDetail) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *RealUserEndpointTestDetail) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *RealUserEndpointTestDetail) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *RealUserEndpointTestDetail) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetCommitted

`func (o *RealUserEndpointTestDetail) GetCommitted() time.Time`

GetCommitted returns the Committed field if non-nil, zero value otherwise.

### GetCommittedOk

`func (o *RealUserEndpointTestDetail) GetCommittedOk() (*time.Time, bool)`

GetCommittedOk returns a tuple with the Committed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitted

`func (o *RealUserEndpointTestDetail) SetCommitted(v time.Time)`

SetCommitted sets Committed field to given value.

### HasCommitted

`func (o *RealUserEndpointTestDetail) HasCommitted() bool`

HasCommitted returns a boolean if a field has been set.


### GetDate

`func (o *RealUserEndpointTestDetail) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *RealUserEndpointTestDetail) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *RealUserEndpointTestDetail) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *RealUserEndpointTestDetail) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetExperienceScore

`func (o *RealUserEndpointTestDetail) GetExperienceScore() float64`

GetExperienceScore returns the ExperienceScore field if non-nil, zero value otherwise.

### GetExperienceScoreOk

`func (o *RealUserEndpointTestDetail) GetExperienceScoreOk() (*float64, bool)`

GetExperienceScoreOk returns a tuple with the ExperienceScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExperienceScore

`func (o *RealUserEndpointTestDetail) SetExperienceScore(v float64)`

SetExperienceScore sets ExperienceScore field to given value.

### HasExperienceScore

`func (o *RealUserEndpointTestDetail) HasExperienceScore() bool`

HasExperienceScore returns a boolean if a field has been set.


### GetNumberOfPages

`func (o *RealUserEndpointTestDetail) GetNumberOfPages() int32`

GetNumberOfPages returns the NumberOfPages field if non-nil, zero value otherwise.

### GetNumberOfPagesOk

`func (o *RealUserEndpointTestDetail) GetNumberOfPagesOk() (*int32, bool)`

GetNumberOfPagesOk returns a tuple with the NumberOfPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfPages

`func (o *RealUserEndpointTestDetail) SetNumberOfPages(v int32)`

SetNumberOfPages sets NumberOfPages field to given value.

### HasNumberOfPages

`func (o *RealUserEndpointTestDetail) HasNumberOfPages() bool`

HasNumberOfPages returns a boolean if a field has been set.


### GetOrganizationName

`func (o *RealUserEndpointTestDetail) GetOrganizationName() string`

GetOrganizationName returns the OrganizationName field if non-nil, zero value otherwise.

### GetOrganizationNameOk

`func (o *RealUserEndpointTestDetail) GetOrganizationNameOk() (*string, bool)`

GetOrganizationNameOk returns a tuple with the OrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationName

`func (o *RealUserEndpointTestDetail) SetOrganizationName(v string)`

SetOrganizationName sets OrganizationName field to given value.

### HasOrganizationName

`func (o *RealUserEndpointTestDetail) HasOrganizationName() bool`

HasOrganizationName returns a boolean if a field has been set.


### GetPort

`func (o *RealUserEndpointTestDetail) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *RealUserEndpointTestDetail) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *RealUserEndpointTestDetail) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *RealUserEndpointTestDetail) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetProtocol

`func (o *RealUserEndpointTestDetail) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *RealUserEndpointTestDetail) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *RealUserEndpointTestDetail) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *RealUserEndpointTestDetail) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetRoundId

`func (o *RealUserEndpointTestDetail) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *RealUserEndpointTestDetail) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *RealUserEndpointTestDetail) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *RealUserEndpointTestDetail) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetSourceAddress

`func (o *RealUserEndpointTestDetail) GetSourceAddress() string`

GetSourceAddress returns the SourceAddress field if non-nil, zero value otherwise.

### GetSourceAddressOk

`func (o *RealUserEndpointTestDetail) GetSourceAddressOk() (*string, bool)`

GetSourceAddressOk returns a tuple with the SourceAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceAddress

`func (o *RealUserEndpointTestDetail) SetSourceAddress(v string)`

SetSourceAddress sets SourceAddress field to given value.

### HasSourceAddress

`func (o *RealUserEndpointTestDetail) HasSourceAddress() bool`

HasSourceAddress returns a boolean if a field has been set.


### GetId

`func (o *RealUserEndpointTestDetail) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RealUserEndpointTestDetail) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RealUserEndpointTestDetail) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RealUserEndpointTestDetail) HasId() bool`

HasId returns a boolean if a field has been set.


### GetVisitedSite

`func (o *RealUserEndpointTestDetail) GetVisitedSite() string`

GetVisitedSite returns the VisitedSite field if non-nil, zero value otherwise.

### GetVisitedSiteOk

`func (o *RealUserEndpointTestDetail) GetVisitedSiteOk() (*string, bool)`

GetVisitedSiteOk returns a tuple with the VisitedSite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitedSite

`func (o *RealUserEndpointTestDetail) SetVisitedSite(v string)`

SetVisitedSite sets VisitedSite field to given value.

### HasVisitedSite

`func (o *RealUserEndpointTestDetail) HasVisitedSite() bool`

HasVisitedSite returns a boolean if a field has been set.


### GetBrowser

`func (o *RealUserEndpointTestDetail) GetBrowser() EndpointBrowser`

GetBrowser returns the Browser field if non-nil, zero value otherwise.

### GetBrowserOk

`func (o *RealUserEndpointTestDetail) GetBrowserOk() (*EndpointBrowser, bool)`

GetBrowserOk returns a tuple with the Browser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowser

`func (o *RealUserEndpointTestDetail) SetBrowser(v EndpointBrowser)`

SetBrowser sets Browser field to given value.

### HasBrowser

`func (o *RealUserEndpointTestDetail) HasBrowser() bool`

HasBrowser returns a boolean if a field has been set.


### GetCoordinates

`func (o *RealUserEndpointTestDetail) GetCoordinates() RealUserEndpointTestCoordinates`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *RealUserEndpointTestDetail) GetCoordinatesOk() (*RealUserEndpointTestCoordinates, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *RealUserEndpointTestDetail) SetCoordinates(v RealUserEndpointTestCoordinates)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *RealUserEndpointTestDetail) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.


### GetPages

`func (o *RealUserEndpointTestDetail) GetPages() []RealUserEndpointTestPage`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *RealUserEndpointTestDetail) GetPagesOk() ([]RealUserEndpointTestPage, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *RealUserEndpointTestDetail) SetPages(v []RealUserEndpointTestPage)`

SetPages sets Pages field to given value.

### HasPages

`func (o *RealUserEndpointTestDetail) HasPages() bool`

HasPages returns a boolean if a field has been set.


### GetNetwork

`func (o *RealUserEndpointTestDetail) GetNetwork() RealUserEndpointTestNetwork`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *RealUserEndpointTestDetail) GetNetworkOk() (*RealUserEndpointTestNetwork, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *RealUserEndpointTestDetail) SetNetwork(v RealUserEndpointTestNetwork)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *RealUserEndpointTestDetail) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


