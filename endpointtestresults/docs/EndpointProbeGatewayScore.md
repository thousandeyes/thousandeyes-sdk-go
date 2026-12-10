# EndpointProbeGatewayScore

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Score** | Pointer to **float64** | A fine-grained score between 0 and 100. | [optional] 
**Quality** | Pointer to [**ApplicationScoreQuality**](ApplicationScoreQuality.md) |  | [optional] 

## Methods

### NewEndpointProbeGatewayScore

`func NewEndpointProbeGatewayScore() *EndpointProbeGatewayScore`

NewEndpointProbeGatewayScore instantiates a new EndpointProbeGatewayScore object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointProbeGatewayScoreWithDefaults

`func NewEndpointProbeGatewayScoreWithDefaults() *EndpointProbeGatewayScore`

NewEndpointProbeGatewayScoreWithDefaults instantiates a new EndpointProbeGatewayScore object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScore

`func (o *EndpointProbeGatewayScore) GetScore() float64`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *EndpointProbeGatewayScore) GetScoreOk() (*float64, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *EndpointProbeGatewayScore) SetScore(v float64)`

SetScore sets Score field to given value.

### HasScore

`func (o *EndpointProbeGatewayScore) HasScore() bool`

HasScore returns a boolean if a field has been set.


### GetQuality

`func (o *EndpointProbeGatewayScore) GetQuality() ApplicationScoreQuality`

GetQuality returns the Quality field if non-nil, zero value otherwise.

### GetQualityOk

`func (o *EndpointProbeGatewayScore) GetQualityOk() (*ApplicationScoreQuality, bool)`

GetQualityOk returns a tuple with the Quality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuality

`func (o *EndpointProbeGatewayScore) SetQuality(v ApplicationScoreQuality)`

SetQuality sets Quality field to given value.

### HasQuality

`func (o *EndpointProbeGatewayScore) HasQuality() bool`

HasQuality returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


