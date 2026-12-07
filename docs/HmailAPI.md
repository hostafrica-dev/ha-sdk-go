# \HmailAPI

All URIs are relative to *https://api.hostafrica.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateHmailAccount**](HmailAPI.md#CreateHmailAccount) | **Post** /hmail/create-hmail-account | 
[**CreateHmailAlias**](HmailAPI.md#CreateHmailAlias) | **Post** /hmail/create-hmail-alias | 
[**CreateHmailForwarder**](HmailAPI.md#CreateHmailForwarder) | **Post** /hmail/create-hmail-forwarder | 
[**DeleteHmailAlias**](HmailAPI.md#DeleteHmailAlias) | **Post** /hmail/delete-hmail-alias | 
[**DeleteHmailForwarder**](HmailAPI.md#DeleteHmailForwarder) | **Post** /hmail/delete-hmail-forwarder | 
[**GetHmailConnectionInfo**](HmailAPI.md#GetHmailConnectionInfo) | **Post** /hmail/get-hmail-connection-info | 
[**GetHmailQuota**](HmailAPI.md#GetHmailQuota) | **Post** /hmail/get-hmail-quota | 
[**GetHmailServiceInfo**](HmailAPI.md#GetHmailServiceInfo) | **Post** /hmail/get-hmail-service-info | 
[**ListHmailAccounts**](HmailAPI.md#ListHmailAccounts) | **Post** /hmail/list-hmail-accounts | 
[**ListHmailAliases**](HmailAPI.md#ListHmailAliases) | **Post** /hmail/list-hmail-aliases | 
[**ListHmailForwarders**](HmailAPI.md#ListHmailForwarders) | **Post** /hmail/list-hmail-forwarders | 
[**ListHmailServices**](HmailAPI.md#ListHmailServices) | **Post** /hmail/list-hmail-services | 
[**UpdateHmailAccount**](HmailAPI.md#UpdateHmailAccount) | **Post** /hmail/update-hmail-account | 



## CreateHmailAccount

> CreateHmailAccountResponseContent CreateHmailAccount(ctx).CreateHmailAccountRequestContent(createHmailAccountRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	createHmailAccountRequestContent := *openapiclient.NewCreateHmailAccountRequestContent("ServiceId_example", "Mail_example", "Password_example", "FirstName_example", "LastName_example") // CreateHmailAccountRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.CreateHmailAccount(context.Background()).CreateHmailAccountRequestContent(createHmailAccountRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.CreateHmailAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateHmailAccount`: CreateHmailAccountResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.CreateHmailAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateHmailAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createHmailAccountRequestContent** | [**CreateHmailAccountRequestContent**](CreateHmailAccountRequestContent.md) |  | 

### Return type

[**CreateHmailAccountResponseContent**](CreateHmailAccountResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateHmailAlias

> CreateHmailAliasResponseContent CreateHmailAlias(ctx).CreateHmailAliasRequestContent(createHmailAliasRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	createHmailAliasRequestContent := *openapiclient.NewCreateHmailAliasRequestContent("ServiceId_example", "MailboxUserId_example", "Alias_example") // CreateHmailAliasRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.CreateHmailAlias(context.Background()).CreateHmailAliasRequestContent(createHmailAliasRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.CreateHmailAlias``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateHmailAlias`: CreateHmailAliasResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.CreateHmailAlias`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateHmailAliasRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createHmailAliasRequestContent** | [**CreateHmailAliasRequestContent**](CreateHmailAliasRequestContent.md) |  | 

### Return type

[**CreateHmailAliasResponseContent**](CreateHmailAliasResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateHmailForwarder

> CreateHmailForwarderResponseContent CreateHmailForwarder(ctx).CreateHmailForwarderRequestContent(createHmailForwarderRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	createHmailForwarderRequestContent := *openapiclient.NewCreateHmailForwarderRequestContent("ServiceId_example", "Address_example", []string{"ForwardTo_example"}) // CreateHmailForwarderRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.CreateHmailForwarder(context.Background()).CreateHmailForwarderRequestContent(createHmailForwarderRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.CreateHmailForwarder``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateHmailForwarder`: CreateHmailForwarderResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.CreateHmailForwarder`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateHmailForwarderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createHmailForwarderRequestContent** | [**CreateHmailForwarderRequestContent**](CreateHmailForwarderRequestContent.md) |  | 

### Return type

[**CreateHmailForwarderResponseContent**](CreateHmailForwarderResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteHmailAlias

> DeleteHmailAliasResponseContent DeleteHmailAlias(ctx).DeleteHmailAliasRequestContent(deleteHmailAliasRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	deleteHmailAliasRequestContent := *openapiclient.NewDeleteHmailAliasRequestContent("ServiceId_example", "MailboxUserId_example", "Alias_example") // DeleteHmailAliasRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.DeleteHmailAlias(context.Background()).DeleteHmailAliasRequestContent(deleteHmailAliasRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.DeleteHmailAlias``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteHmailAlias`: DeleteHmailAliasResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.DeleteHmailAlias`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteHmailAliasRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteHmailAliasRequestContent** | [**DeleteHmailAliasRequestContent**](DeleteHmailAliasRequestContent.md) |  | 

### Return type

[**DeleteHmailAliasResponseContent**](DeleteHmailAliasResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteHmailForwarder

> DeleteHmailForwarderResponseContent DeleteHmailForwarder(ctx).DeleteHmailForwarderRequestContent(deleteHmailForwarderRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	deleteHmailForwarderRequestContent := *openapiclient.NewDeleteHmailForwarderRequestContent("ServiceId_example", "Address_example") // DeleteHmailForwarderRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.DeleteHmailForwarder(context.Background()).DeleteHmailForwarderRequestContent(deleteHmailForwarderRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.DeleteHmailForwarder``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteHmailForwarder`: DeleteHmailForwarderResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.DeleteHmailForwarder`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteHmailForwarderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteHmailForwarderRequestContent** | [**DeleteHmailForwarderRequestContent**](DeleteHmailForwarderRequestContent.md) |  | 

### Return type

[**DeleteHmailForwarderResponseContent**](DeleteHmailForwarderResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHmailConnectionInfo

> GetHmailConnectionInfoResponseContent GetHmailConnectionInfo(ctx).GetHmailConnectionInfoRequestContent(getHmailConnectionInfoRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	getHmailConnectionInfoRequestContent := *openapiclient.NewGetHmailConnectionInfoRequestContent() // GetHmailConnectionInfoRequestContent |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.GetHmailConnectionInfo(context.Background()).GetHmailConnectionInfoRequestContent(getHmailConnectionInfoRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.GetHmailConnectionInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHmailConnectionInfo`: GetHmailConnectionInfoResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.GetHmailConnectionInfo`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetHmailConnectionInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **getHmailConnectionInfoRequestContent** | [**GetHmailConnectionInfoRequestContent**](GetHmailConnectionInfoRequestContent.md) |  | 

### Return type

[**GetHmailConnectionInfoResponseContent**](GetHmailConnectionInfoResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHmailQuota

> GetHmailQuotaResponseContent GetHmailQuota(ctx).GetHmailQuotaRequestContent(getHmailQuotaRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	getHmailQuotaRequestContent := *openapiclient.NewGetHmailQuotaRequestContent("ServiceId_example") // GetHmailQuotaRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.GetHmailQuota(context.Background()).GetHmailQuotaRequestContent(getHmailQuotaRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.GetHmailQuota``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHmailQuota`: GetHmailQuotaResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.GetHmailQuota`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetHmailQuotaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **getHmailQuotaRequestContent** | [**GetHmailQuotaRequestContent**](GetHmailQuotaRequestContent.md) |  | 

### Return type

[**GetHmailQuotaResponseContent**](GetHmailQuotaResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHmailServiceInfo

> GetHmailServiceInfoResponseContent GetHmailServiceInfo(ctx).GetHmailServiceInfoRequestContent(getHmailServiceInfoRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	getHmailServiceInfoRequestContent := *openapiclient.NewGetHmailServiceInfoRequestContent("ServiceId_example") // GetHmailServiceInfoRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.GetHmailServiceInfo(context.Background()).GetHmailServiceInfoRequestContent(getHmailServiceInfoRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.GetHmailServiceInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHmailServiceInfo`: GetHmailServiceInfoResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.GetHmailServiceInfo`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetHmailServiceInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **getHmailServiceInfoRequestContent** | [**GetHmailServiceInfoRequestContent**](GetHmailServiceInfoRequestContent.md) |  | 

### Return type

[**GetHmailServiceInfoResponseContent**](GetHmailServiceInfoResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListHmailAccounts

> ListHmailAccountsResponseContent ListHmailAccounts(ctx).ListHmailAccountsRequestContent(listHmailAccountsRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	listHmailAccountsRequestContent := *openapiclient.NewListHmailAccountsRequestContent("ServiceId_example") // ListHmailAccountsRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.ListHmailAccounts(context.Background()).ListHmailAccountsRequestContent(listHmailAccountsRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.ListHmailAccounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListHmailAccounts`: ListHmailAccountsResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.ListHmailAccounts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListHmailAccountsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **listHmailAccountsRequestContent** | [**ListHmailAccountsRequestContent**](ListHmailAccountsRequestContent.md) |  | 

### Return type

[**ListHmailAccountsResponseContent**](ListHmailAccountsResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListHmailAliases

> ListHmailAliasesResponseContent ListHmailAliases(ctx).ListHmailAliasesRequestContent(listHmailAliasesRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	listHmailAliasesRequestContent := *openapiclient.NewListHmailAliasesRequestContent("ServiceId_example") // ListHmailAliasesRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.ListHmailAliases(context.Background()).ListHmailAliasesRequestContent(listHmailAliasesRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.ListHmailAliases``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListHmailAliases`: ListHmailAliasesResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.ListHmailAliases`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListHmailAliasesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **listHmailAliasesRequestContent** | [**ListHmailAliasesRequestContent**](ListHmailAliasesRequestContent.md) |  | 

### Return type

[**ListHmailAliasesResponseContent**](ListHmailAliasesResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListHmailForwarders

> ListHmailForwardersResponseContent ListHmailForwarders(ctx).ListHmailForwardersRequestContent(listHmailForwardersRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	listHmailForwardersRequestContent := *openapiclient.NewListHmailForwardersRequestContent("ServiceId_example") // ListHmailForwardersRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.ListHmailForwarders(context.Background()).ListHmailForwardersRequestContent(listHmailForwardersRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.ListHmailForwarders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListHmailForwarders`: ListHmailForwardersResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.ListHmailForwarders`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListHmailForwardersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **listHmailForwardersRequestContent** | [**ListHmailForwardersRequestContent**](ListHmailForwardersRequestContent.md) |  | 

### Return type

[**ListHmailForwardersResponseContent**](ListHmailForwardersResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListHmailServices

> ListHmailServicesResponseContent ListHmailServices(ctx).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.ListHmailServices(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.ListHmailServices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListHmailServices`: ListHmailServicesResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.ListHmailServices`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListHmailServicesRequest struct via the builder pattern


### Return type

[**ListHmailServicesResponseContent**](ListHmailServicesResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateHmailAccount

> UpdateHmailAccountResponseContent UpdateHmailAccount(ctx).UpdateHmailAccountRequestContent(updateHmailAccountRequestContent).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/hostafrica/ha-sdk-go"
)

func main() {
	updateHmailAccountRequestContent := *openapiclient.NewUpdateHmailAccountRequestContent("ServiceId_example", "MailboxUserId_example") // UpdateHmailAccountRequestContent | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HmailAPI.UpdateHmailAccount(context.Background()).UpdateHmailAccountRequestContent(updateHmailAccountRequestContent).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HmailAPI.UpdateHmailAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateHmailAccount`: UpdateHmailAccountResponseContent
	fmt.Fprintf(os.Stdout, "Response from `HmailAPI.UpdateHmailAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateHmailAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **updateHmailAccountRequestContent** | [**UpdateHmailAccountRequestContent**](UpdateHmailAccountRequestContent.md) |  | 

### Return type

[**UpdateHmailAccountResponseContent**](UpdateHmailAccountResponseContent.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

