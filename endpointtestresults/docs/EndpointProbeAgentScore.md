# EndpointProbeAgentScore

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Score** | Pointer to **float64** | A fine-grained score between 0 and 100. | [optional] 
**Quality** | Pointer to [**ApplicationScoreQuality**](ApplicationScoreQuality.md) |  | [optional] 

## Methods

### NewEndpointProbeAgentScore

`func NewEndpointProbeAgentScore() *EndpointProbeAgentScore`

NewEndpointProbeAgentScore instantiates a new EndpointProbeAgentScore object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointProbeAgentScoreWithDefaults

`func NewEndpointProbeAgentScoreWithDefaults() *EndpointProbeAgentScore`

NewEndpointProbeAgentScoreWithDefaults instantiates a new EndpointProbeAgentScore object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScore

`func (o *EndpointProbeAgentScore) GetScore() float64`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *EndpointProbeAgentScore) GetScoreOk() (*float64, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *EndpointProbeAgentScore) SetScore(v float64)`

SetScore sets Score field to given value.

### HasScore

`func (o *EndpointProbeAgentScore) HasScore() bool`

HasScore returns a boolean if a field has been set.


### GetQuality

`func (o *EndpointProbeAgentScore) GetQuality() ApplicationScoreQuality`

GetQuality returns the Quality field if non-nil, zero value otherwise.

### GetQualityOk

`func (o *EndpointProbeAgentScore) GetQualityOk() (*ApplicationScoreQuality, bool)`

GetQualityOk returns a tuple with the Quality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuality

`func (o *EndpointProbeAgentScore) SetQuality(v ApplicationScoreQuality)`

SetQuality sets Quality field to given value.

### HasQuality

`func (o *EndpointProbeAgentScore) HasQuality() bool`

HasQuality returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


