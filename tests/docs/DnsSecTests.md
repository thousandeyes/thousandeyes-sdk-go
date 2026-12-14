# DnsSecTests

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tests** | Pointer to [**[]UnexpandedDnsSecTest**](UnexpandedDnsSecTest.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewDnsSecTests

`func NewDnsSecTests() *DnsSecTests`

NewDnsSecTests instantiates a new DnsSecTests object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsSecTestsWithDefaults

`func NewDnsSecTestsWithDefaults() *DnsSecTests`

NewDnsSecTestsWithDefaults instantiates a new DnsSecTests object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTests

`func (o *DnsSecTests) GetTests() []UnexpandedDnsSecTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *DnsSecTests) GetTestsOk() ([]UnexpandedDnsSecTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *DnsSecTests) SetTests(v []UnexpandedDnsSecTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *DnsSecTests) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetLinks

`func (o *DnsSecTests) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DnsSecTests) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DnsSecTests) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DnsSecTests) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


