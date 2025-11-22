This software represents a Consumer service in golang that supports the following functionality

1. Regular polling of a REST API endpoint
2. Publishing to a message broker if there is a modification in data receieved
3. Saving of data to a S3 bucket

**No Live clients have been implemented for this service, however dry clients are implemented and functional**

To run the service in dry mode for 60 seconds, please execute the following
```bash
task build # build the service from the taskfile
.\consumer.exe -duration=60 -mode=dry
```
# Key Features

## Clean Coding

1. All code has been validated with golangci-lint
2. Each component of the service is split into it's own designated package, which allows for separation of concerns, reusability and contained testing

## Stubbing

All external dependencies are abstracted behind interfaces with dual implementations:

**Dry implementations** serve as built-in stubs for development and testing. They use in-memory storage and logging, requiring no external services. This enables rapid iteration and testing without infrastructure setup.

**Live implementations** contain production integrations (marked as `TODO: Implement`). The architecture is ready for real Kafka, S3, and HTTP implementations without changing business logic.

### Mockery Integration

The project supports [Mockery](https://github.com/vektra/mockery) for generating  mocks from the service interfaces.

These can be used to validate expected logic for the services in unit testing.

```go
import "consumer-service/internal/broker/mocks"

func TestPublish(t *testing.T) {
    mockBroker := mocks.NewBroker(t)
    mockBroker.On("Publish", mock.Anything, mock.Anything).Return(nil)
    // Test code using mockBroker
}
```

## Interfaces

All services are defined as interfaces:

This enables:

- dry and live implementations
- substitution of real implementations with mocks during testing

# Service Information

## Broker

Broker defines a dry and live client which implements the connecting, publishing and closing of messages to a broker service such as one provisioned by Kafka.

## Bucket

Bucket defines a dry and live client that saves change event information for data received by the REST API. This is used to determine whether there has been an identified change in the data since it was last receieved.

This is not explictly neccessary if the service is not expected to retain the last state if it is restarted, however a persistent storage method is neccessary if you would like the service to be stateful.

## HTTP

HTTP implements a live and dry implement of a simple cliet that fetches data from an associated http.Client.

## Core

Core contains common packages and structures within the service. Change detector is an object meant to identify whether a current event and previous event are identical. For the sake of this implement it is just checking the ID, however it can alternatively check a hash of the data, or other fields, hence the use of interfaces to allow for alternate implementations and mocking.
