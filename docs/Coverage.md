# Coverage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Object** | **string** |  | 
**Verification** | **string** |  | 
**Address** | **string** |  | 
**Covered** | **bool** |  | 
**Path** | Pointer to **NullableString** | The derivation path below the proven key (e.g. 0/12), when covered. | [optional] 
**Reason** | Pointer to **string** | Why not, when not covered. | [optional] 

## Methods

### NewCoverage

`func NewCoverage(object string, verification string, address string, covered bool, ) *Coverage`

NewCoverage instantiates a new Coverage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCoverageWithDefaults

`func NewCoverageWithDefaults() *Coverage`

NewCoverageWithDefaults instantiates a new Coverage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetObject

`func (o *Coverage) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *Coverage) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *Coverage) SetObject(v string)`

SetObject sets Object field to given value.


### GetVerification

`func (o *Coverage) GetVerification() string`

GetVerification returns the Verification field if non-nil, zero value otherwise.

### GetVerificationOk

`func (o *Coverage) GetVerificationOk() (*string, bool)`

GetVerificationOk returns a tuple with the Verification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerification

`func (o *Coverage) SetVerification(v string)`

SetVerification sets Verification field to given value.


### GetAddress

`func (o *Coverage) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *Coverage) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *Coverage) SetAddress(v string)`

SetAddress sets Address field to given value.


### GetCovered

`func (o *Coverage) GetCovered() bool`

GetCovered returns the Covered field if non-nil, zero value otherwise.

### GetCoveredOk

`func (o *Coverage) GetCoveredOk() (*bool, bool)`

GetCoveredOk returns a tuple with the Covered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCovered

`func (o *Coverage) SetCovered(v bool)`

SetCovered sets Covered field to given value.


### GetPath

`func (o *Coverage) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *Coverage) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *Coverage) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *Coverage) HasPath() bool`

HasPath returns a boolean if a field has been set.

### SetPathNil

`func (o *Coverage) SetPathNil(b bool)`

 SetPathNil sets the value for Path to be an explicit nil

### UnsetPath
`func (o *Coverage) UnsetPath()`

UnsetPath ensures that no value is present for Path, not even an explicit nil
### GetReason

`func (o *Coverage) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *Coverage) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *Coverage) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *Coverage) HasReason() bool`

HasReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


