# \CustomersAPI

All URIs are relative to *https://addressproofs.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CloseCustomer**](CustomersAPI.md#CloseCustomer) | **Post** /customers/close | Record that a customer relationship ended
[**EraseCustomer**](CustomersAPI.md#EraseCustomer) | **Post** /customers/erase | Erase a customer&#39;s records
[**ReopenCustomer**](CustomersAPI.md#ReopenCustomer) | **Post** /customers/reopen | Undo a customer closure
[**RestoreCustomer**](CustomersAPI.md#RestoreCustomer) | **Post** /customers/restore | Restore an erased customer&#39;s records



## CloseCustomer

> CustomerClosure CloseCustomer(ctx).CloseCustomerRequest(closeCustomerRequest).Execute()

Record that a customer relationship ended



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	closeCustomerRequest := *openapiclient.NewCloseCustomerRequest("cust_8213") // CloseCustomerRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CustomersAPI.CloseCustomer(context.Background()).CloseCustomerRequest(closeCustomerRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CustomersAPI.CloseCustomer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CloseCustomer`: CustomerClosure
	fmt.Fprintf(os.Stdout, "Response from `CustomersAPI.CloseCustomer`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCloseCustomerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **closeCustomerRequest** | [**CloseCustomerRequest**](CloseCustomerRequest.md) |  | 

### Return type

[**CustomerClosure**](CustomerClosure.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EraseCustomer

> CustomerErased EraseCustomer(ctx).CustomerRefRequest(customerRefRequest).Execute()

Erase a customer's records



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	customerRefRequest := *openapiclient.NewCustomerRefRequest("cust_8213") // CustomerRefRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CustomersAPI.EraseCustomer(context.Background()).CustomerRefRequest(customerRefRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CustomersAPI.EraseCustomer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EraseCustomer`: CustomerErased
	fmt.Fprintf(os.Stdout, "Response from `CustomersAPI.EraseCustomer`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEraseCustomerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **customerRefRequest** | [**CustomerRefRequest**](CustomerRefRequest.md) |  | 

### Return type

[**CustomerErased**](CustomerErased.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReopenCustomer

> CustomerReopened ReopenCustomer(ctx).CustomerRefRequest(customerRefRequest).Execute()

Undo a customer closure

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	customerRefRequest := *openapiclient.NewCustomerRefRequest("cust_8213") // CustomerRefRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CustomersAPI.ReopenCustomer(context.Background()).CustomerRefRequest(customerRefRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CustomersAPI.ReopenCustomer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReopenCustomer`: CustomerReopened
	fmt.Fprintf(os.Stdout, "Response from `CustomersAPI.ReopenCustomer`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReopenCustomerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **customerRefRequest** | [**CustomerRefRequest**](CustomerRefRequest.md) |  | 

### Return type

[**CustomerReopened**](CustomerReopened.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreCustomer

> CustomerRestored RestoreCustomer(ctx).CustomerRefRequest(customerRefRequest).Execute()

Restore an erased customer's records



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/addressproofs/addressproofs-go"
)

func main() {
	customerRefRequest := *openapiclient.NewCustomerRefRequest("cust_8213") // CustomerRefRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CustomersAPI.RestoreCustomer(context.Background()).CustomerRefRequest(customerRefRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CustomersAPI.RestoreCustomer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreCustomer`: CustomerRestored
	fmt.Fprintf(os.Stdout, "Response from `CustomersAPI.RestoreCustomer`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRestoreCustomerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **customerRefRequest** | [**CustomerRefRequest**](CustomerRefRequest.md) |  | 

### Return type

[**CustomerRestored**](CustomerRestored.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

