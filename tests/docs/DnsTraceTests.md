# DnsTraceTests

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tests** | Pointer to [**[]UnexpandedDnsTraceTest**](UnexpandedDnsTraceTest.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewDnsTraceTests

`func NewDnsTraceTests() *DnsTraceTests`

NewDnsTraceTests instantiates a new DnsTraceTests object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsTraceTestsWithDefaults

`func NewDnsTraceTestsWithDefaults() *DnsTraceTests`

NewDnsTraceTestsWithDefaults instantiates a new DnsTraceTests object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTests

`func (o *DnsTraceTests) GetTests() []UnexpandedDnsTraceTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *DnsTraceTests) GetTestsOk() ([]UnexpandedDnsTraceTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *DnsTraceTests) SetTests(v []UnexpandedDnsTraceTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *DnsTraceTests) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetLinks

`func (o *DnsTraceTests) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DnsTraceTests) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DnsTraceTests) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DnsTraceTests) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


