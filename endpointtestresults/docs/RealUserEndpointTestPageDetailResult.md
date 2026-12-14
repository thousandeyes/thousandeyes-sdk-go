# RealUserEndpointTestPageDetailResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Har** | Pointer to **map[string]interface{}** | A HAR object according to the [HTTP Archive 1.2 specifications](http://www.softwareishard.com/blog/har-12-spec/), with an additional &#x60;systemMetrics&#x60; property. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewRealUserEndpointTestPageDetailResult

`func NewRealUserEndpointTestPageDetailResult() *RealUserEndpointTestPageDetailResult`

NewRealUserEndpointTestPageDetailResult instantiates a new RealUserEndpointTestPageDetailResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestPageDetailResultWithDefaults

`func NewRealUserEndpointTestPageDetailResultWithDefaults() *RealUserEndpointTestPageDetailResult`

NewRealUserEndpointTestPageDetailResultWithDefaults instantiates a new RealUserEndpointTestPageDetailResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHar

`func (o *RealUserEndpointTestPageDetailResult) GetHar() map[string]interface{}`

GetHar returns the Har field if non-nil, zero value otherwise.

### GetHarOk

`func (o *RealUserEndpointTestPageDetailResult) GetHarOk() (map[string]interface{}, bool)`

GetHarOk returns a tuple with the Har field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHar

`func (o *RealUserEndpointTestPageDetailResult) SetHar(v map[string]interface{})`

SetHar sets Har field to given value.

### HasHar

`func (o *RealUserEndpointTestPageDetailResult) HasHar() bool`

HasHar returns a boolean if a field has been set.


### GetLinks

`func (o *RealUserEndpointTestPageDetailResult) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *RealUserEndpointTestPageDetailResult) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *RealUserEndpointTestPageDetailResult) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *RealUserEndpointTestPageDetailResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


