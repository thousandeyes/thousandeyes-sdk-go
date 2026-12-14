# ApiOutagesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Outages** | Pointer to [**[]ApiOutage**](ApiOutage.md) | List of application outages. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiOutagesResponse

`func NewApiOutagesResponse() *ApiOutagesResponse`

NewApiOutagesResponse instantiates a new ApiOutagesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiOutagesResponseWithDefaults

`func NewApiOutagesResponseWithDefaults() *ApiOutagesResponse`

NewApiOutagesResponseWithDefaults instantiates a new ApiOutagesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOutages

`func (o *ApiOutagesResponse) GetOutages() []ApiOutage`

GetOutages returns the Outages field if non-nil, zero value otherwise.

### GetOutagesOk

`func (o *ApiOutagesResponse) GetOutagesOk() ([]ApiOutage, bool)`

GetOutagesOk returns a tuple with the Outages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutages

`func (o *ApiOutagesResponse) SetOutages(v []ApiOutage)`

SetOutages sets Outages field to given value.

### HasOutages

`func (o *ApiOutagesResponse) HasOutages() bool`

HasOutages returns a boolean if a field has been set.


### GetLinks

`func (o *ApiOutagesResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiOutagesResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiOutagesResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiOutagesResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


