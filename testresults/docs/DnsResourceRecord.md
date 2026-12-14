# DnsResourceRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Record name. | [optional] [readonly] 
**Type** | Pointer to [**DnsResourceRecordType**](DnsResourceRecordType.md) |  | [optional] 
**Class** | Pointer to [**DnsResourceRecordClass**](DnsResourceRecordClass.md) |  | [optional] 
**Ttl** | Pointer to **int32** | Time to live in seconds. | [optional] [readonly] 
**Data** | Pointer to **string** | Record data (RDATA). | [optional] [readonly] 

## Methods

### NewDnsResourceRecord

`func NewDnsResourceRecord() *DnsResourceRecord`

NewDnsResourceRecord instantiates a new DnsResourceRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsResourceRecordWithDefaults

`func NewDnsResourceRecordWithDefaults() *DnsResourceRecord`

NewDnsResourceRecordWithDefaults instantiates a new DnsResourceRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *DnsResourceRecord) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DnsResourceRecord) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DnsResourceRecord) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DnsResourceRecord) HasName() bool`

HasName returns a boolean if a field has been set.


### GetType

`func (o *DnsResourceRecord) GetType() DnsResourceRecordType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DnsResourceRecord) GetTypeOk() (*DnsResourceRecordType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DnsResourceRecord) SetType(v DnsResourceRecordType)`

SetType sets Type field to given value.

### HasType

`func (o *DnsResourceRecord) HasType() bool`

HasType returns a boolean if a field has been set.


### GetClass

`func (o *DnsResourceRecord) GetClass() DnsResourceRecordClass`

GetClass returns the Class field if non-nil, zero value otherwise.

### GetClassOk

`func (o *DnsResourceRecord) GetClassOk() (*DnsResourceRecordClass, bool)`

GetClassOk returns a tuple with the Class field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClass

`func (o *DnsResourceRecord) SetClass(v DnsResourceRecordClass)`

SetClass sets Class field to given value.

### HasClass

`func (o *DnsResourceRecord) HasClass() bool`

HasClass returns a boolean if a field has been set.


### GetTtl

`func (o *DnsResourceRecord) GetTtl() int32`

GetTtl returns the Ttl field if non-nil, zero value otherwise.

### GetTtlOk

`func (o *DnsResourceRecord) GetTtlOk() (*int32, bool)`

GetTtlOk returns a tuple with the Ttl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTtl

`func (o *DnsResourceRecord) SetTtl(v int32)`

SetTtl sets Ttl field to given value.

### HasTtl

`func (o *DnsResourceRecord) HasTtl() bool`

HasTtl returns a boolean if a field has been set.


### GetData

`func (o *DnsResourceRecord) GetData() string`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *DnsResourceRecord) GetDataOk() (*string, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *DnsResourceRecord) SetData(v string)`

SetData sets Data field to given value.

### HasData

`func (o *DnsResourceRecord) HasData() bool`

HasData returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


