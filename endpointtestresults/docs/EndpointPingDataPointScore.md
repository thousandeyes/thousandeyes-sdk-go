# EndpointPingDataPointScore

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApplicationScore** | Pointer to **float64** | A fine-grained score between 0 and 100. | [optional] 
**Quality** | Pointer to [**ApplicationScoreQuality**](ApplicationScoreQuality.md) |  | [optional] 

## Methods

### NewEndpointPingDataPointScore

`func NewEndpointPingDataPointScore() *EndpointPingDataPointScore`

NewEndpointPingDataPointScore instantiates a new EndpointPingDataPointScore object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointPingDataPointScoreWithDefaults

`func NewEndpointPingDataPointScoreWithDefaults() *EndpointPingDataPointScore`

NewEndpointPingDataPointScoreWithDefaults instantiates a new EndpointPingDataPointScore object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplicationScore

`func (o *EndpointPingDataPointScore) GetApplicationScore() float64`

GetApplicationScore returns the ApplicationScore field if non-nil, zero value otherwise.

### GetApplicationScoreOk

`func (o *EndpointPingDataPointScore) GetApplicationScoreOk() (*float64, bool)`

GetApplicationScoreOk returns a tuple with the ApplicationScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplicationScore

`func (o *EndpointPingDataPointScore) SetApplicationScore(v float64)`

SetApplicationScore sets ApplicationScore field to given value.

### HasApplicationScore

`func (o *EndpointPingDataPointScore) HasApplicationScore() bool`

HasApplicationScore returns a boolean if a field has been set.


### GetQuality

`func (o *EndpointPingDataPointScore) GetQuality() ApplicationScoreQuality`

GetQuality returns the Quality field if non-nil, zero value otherwise.

### GetQualityOk

`func (o *EndpointPingDataPointScore) GetQualityOk() (*ApplicationScoreQuality, bool)`

GetQualityOk returns a tuple with the Quality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuality

`func (o *EndpointPingDataPointScore) SetQuality(v ApplicationScoreQuality)`

SetQuality sets Quality field to given value.

### HasQuality

`func (o *EndpointPingDataPointScore) HasQuality() bool`

HasQuality returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


