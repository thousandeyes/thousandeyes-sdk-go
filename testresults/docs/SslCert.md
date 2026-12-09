# SslCert

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DaysUntilExpiry** | Pointer to **int32** | Days until certificate expires, rounded down. 0 is shown if there are less than 24 hours remaining. Calculated when the test was executed. | [optional] 
**IsFetchDateInValidCertDateRange** | Pointer to **bool** | True when certificate fetch date is within the valid certificate date range, false otherwise | [optional] 
**HasValidSigningCert** | Pointer to **bool** | This field is implicitly true; it is output only when false. false indicates this certificate was missing a valid signing certificate in the chain. | [optional] 
**IssuerName** | Pointer to **string** | Certificate issuer | [optional] 
**ValidBefore** | Pointer to **time.Time** | Certificate is not valid after this date | [optional] 
**ValidAfter** | Pointer to **time.Time** | Certificate is not valid before this date | [optional] 
**SubjectAlternativeNames** | Pointer to **[]string** | Alternative name(s) of the certificate subject, extracted from the Subject Alternative Name (SAN) X.509 certificate extension, for example example.com, www2.example.com | [optional] 
**SubjectName** | Pointer to **string** | certificate’s subject name - a value of the common name (CN) RDN from the certificate’s Subject attribute, for example www.example.com | [optional] 

## Methods

### NewSslCert

`func NewSslCert() *SslCert`

NewSslCert instantiates a new SslCert object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSslCertWithDefaults

`func NewSslCertWithDefaults() *SslCert`

NewSslCertWithDefaults instantiates a new SslCert object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDaysUntilExpiry

`func (o *SslCert) GetDaysUntilExpiry() int32`

GetDaysUntilExpiry returns the DaysUntilExpiry field if non-nil, zero value otherwise.

### GetDaysUntilExpiryOk

`func (o *SslCert) GetDaysUntilExpiryOk() (*int32, bool)`

GetDaysUntilExpiryOk returns a tuple with the DaysUntilExpiry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDaysUntilExpiry

`func (o *SslCert) SetDaysUntilExpiry(v int32)`

SetDaysUntilExpiry sets DaysUntilExpiry field to given value.

### HasDaysUntilExpiry

`func (o *SslCert) HasDaysUntilExpiry() bool`

HasDaysUntilExpiry returns a boolean if a field has been set.


### GetIsFetchDateInValidCertDateRange

`func (o *SslCert) GetIsFetchDateInValidCertDateRange() bool`

GetIsFetchDateInValidCertDateRange returns the IsFetchDateInValidCertDateRange field if non-nil, zero value otherwise.

### GetIsFetchDateInValidCertDateRangeOk

`func (o *SslCert) GetIsFetchDateInValidCertDateRangeOk() (*bool, bool)`

GetIsFetchDateInValidCertDateRangeOk returns a tuple with the IsFetchDateInValidCertDateRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsFetchDateInValidCertDateRange

`func (o *SslCert) SetIsFetchDateInValidCertDateRange(v bool)`

SetIsFetchDateInValidCertDateRange sets IsFetchDateInValidCertDateRange field to given value.

### HasIsFetchDateInValidCertDateRange

`func (o *SslCert) HasIsFetchDateInValidCertDateRange() bool`

HasIsFetchDateInValidCertDateRange returns a boolean if a field has been set.


### GetHasValidSigningCert

`func (o *SslCert) GetHasValidSigningCert() bool`

GetHasValidSigningCert returns the HasValidSigningCert field if non-nil, zero value otherwise.

### GetHasValidSigningCertOk

`func (o *SslCert) GetHasValidSigningCertOk() (*bool, bool)`

GetHasValidSigningCertOk returns a tuple with the HasValidSigningCert field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasValidSigningCert

`func (o *SslCert) SetHasValidSigningCert(v bool)`

SetHasValidSigningCert sets HasValidSigningCert field to given value.

### HasHasValidSigningCert

`func (o *SslCert) HasHasValidSigningCert() bool`

HasHasValidSigningCert returns a boolean if a field has been set.


### GetIssuerName

`func (o *SslCert) GetIssuerName() string`

GetIssuerName returns the IssuerName field if non-nil, zero value otherwise.

### GetIssuerNameOk

`func (o *SslCert) GetIssuerNameOk() (*string, bool)`

GetIssuerNameOk returns a tuple with the IssuerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuerName

`func (o *SslCert) SetIssuerName(v string)`

SetIssuerName sets IssuerName field to given value.

### HasIssuerName

`func (o *SslCert) HasIssuerName() bool`

HasIssuerName returns a boolean if a field has been set.


### GetValidBefore

`func (o *SslCert) GetValidBefore() time.Time`

GetValidBefore returns the ValidBefore field if non-nil, zero value otherwise.

### GetValidBeforeOk

`func (o *SslCert) GetValidBeforeOk() (*time.Time, bool)`

GetValidBeforeOk returns a tuple with the ValidBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidBefore

`func (o *SslCert) SetValidBefore(v time.Time)`

SetValidBefore sets ValidBefore field to given value.

### HasValidBefore

`func (o *SslCert) HasValidBefore() bool`

HasValidBefore returns a boolean if a field has been set.


### GetValidAfter

`func (o *SslCert) GetValidAfter() time.Time`

GetValidAfter returns the ValidAfter field if non-nil, zero value otherwise.

### GetValidAfterOk

`func (o *SslCert) GetValidAfterOk() (*time.Time, bool)`

GetValidAfterOk returns a tuple with the ValidAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidAfter

`func (o *SslCert) SetValidAfter(v time.Time)`

SetValidAfter sets ValidAfter field to given value.

### HasValidAfter

`func (o *SslCert) HasValidAfter() bool`

HasValidAfter returns a boolean if a field has been set.


### GetSubjectAlternativeNames

`func (o *SslCert) GetSubjectAlternativeNames() []string`

GetSubjectAlternativeNames returns the SubjectAlternativeNames field if non-nil, zero value otherwise.

### GetSubjectAlternativeNamesOk

`func (o *SslCert) GetSubjectAlternativeNamesOk() ([]string, bool)`

GetSubjectAlternativeNamesOk returns a tuple with the SubjectAlternativeNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectAlternativeNames

`func (o *SslCert) SetSubjectAlternativeNames(v []string)`

SetSubjectAlternativeNames sets SubjectAlternativeNames field to given value.

### HasSubjectAlternativeNames

`func (o *SslCert) HasSubjectAlternativeNames() bool`

HasSubjectAlternativeNames returns a boolean if a field has been set.


### GetSubjectName

`func (o *SslCert) GetSubjectName() string`

GetSubjectName returns the SubjectName field if non-nil, zero value otherwise.

### GetSubjectNameOk

`func (o *SslCert) GetSubjectNameOk() (*string, bool)`

GetSubjectNameOk returns a tuple with the SubjectName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectName

`func (o *SslCert) SetSubjectName(v string)`

SetSubjectName sets SubjectName field to given value.

### HasSubjectName

`func (o *SslCert) HasSubjectName() bool`

HasSubjectName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


