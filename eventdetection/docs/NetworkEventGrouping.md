# NetworkEventGrouping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SourceAsn** | Pointer to **int32** | AS number of the source network (for network-pop and network events). | [optional] [readonly] 
**DestAsn** | Pointer to **int32** | AS number of the destination network (for network events). | [optional] [readonly] 
**SourceCountryCode** | Pointer to **string** | The source network&#39;s country code (for network-pop and network events). | [optional] [readonly] 

## Methods

### NewNetworkEventGrouping

`func NewNetworkEventGrouping() *NetworkEventGrouping`

NewNetworkEventGrouping instantiates a new NetworkEventGrouping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkEventGroupingWithDefaults

`func NewNetworkEventGroupingWithDefaults() *NetworkEventGrouping`

NewNetworkEventGroupingWithDefaults instantiates a new NetworkEventGrouping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSourceAsn

`func (o *NetworkEventGrouping) GetSourceAsn() int32`

GetSourceAsn returns the SourceAsn field if non-nil, zero value otherwise.

### GetSourceAsnOk

`func (o *NetworkEventGrouping) GetSourceAsnOk() (*int32, bool)`

GetSourceAsnOk returns a tuple with the SourceAsn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceAsn

`func (o *NetworkEventGrouping) SetSourceAsn(v int32)`

SetSourceAsn sets SourceAsn field to given value.

### HasSourceAsn

`func (o *NetworkEventGrouping) HasSourceAsn() bool`

HasSourceAsn returns a boolean if a field has been set.


### GetDestAsn

`func (o *NetworkEventGrouping) GetDestAsn() int32`

GetDestAsn returns the DestAsn field if non-nil, zero value otherwise.

### GetDestAsnOk

`func (o *NetworkEventGrouping) GetDestAsnOk() (*int32, bool)`

GetDestAsnOk returns a tuple with the DestAsn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestAsn

`func (o *NetworkEventGrouping) SetDestAsn(v int32)`

SetDestAsn sets DestAsn field to given value.

### HasDestAsn

`func (o *NetworkEventGrouping) HasDestAsn() bool`

HasDestAsn returns a boolean if a field has been set.


### GetSourceCountryCode

`func (o *NetworkEventGrouping) GetSourceCountryCode() string`

GetSourceCountryCode returns the SourceCountryCode field if non-nil, zero value otherwise.

### GetSourceCountryCodeOk

`func (o *NetworkEventGrouping) GetSourceCountryCodeOk() (*string, bool)`

GetSourceCountryCodeOk returns a tuple with the SourceCountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceCountryCode

`func (o *NetworkEventGrouping) SetSourceCountryCode(v string)`

SetSourceCountryCode sets SourceCountryCode field to given value.

### HasSourceCountryCode

`func (o *NetworkEventGrouping) HasSourceCountryCode() bool`

HasSourceCountryCode returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


