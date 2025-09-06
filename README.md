# circleci-health-check


### Dagger Fucntions

BuildAndPublish: The function that builds and publishes a Docker image
```cmd
dagger call build-and-publish \
  --source=./my-app \
  --username=myusername \
  --password=env:DOCKER_PASSWORD \
  --repository=myorg/myapp \
  --tag=v1.0.0
```

### Multi-platform build
```cmd
dagger call build-and-publish \
  --source=./my-app \
  --username=myusername \
  --password=env:DOCKER_PASSWORD \
  --repository=myorg/myapp \
  --tag=latest \
  --platform=linux/amd64,linux/arm64
```

### Build with custom arguments
```cmd
dagger call build-and-publish \
  --source=./my-app \
  --username=myusername \
  --password=env:DOCKER_PASSWORD \
  --repository=myorg/myapp \
  --dockerfile=./docker/Dockerfile.prod \
  --build-args=ENVIRONMENT=production,VERSION=1.2.3 \
  --target=production
```

BuildOnly: Builds an image without publishing (useful for testing)
```cmd
dagger call buildonly \
  --source=./my-app \
  --username=myusername \
  --password=env:DOCKER_PASSWORD \
  --repository=myorg/myapp \
  --tag=v1.0.0
```

PublishImage: Publishes a pre-built container
```cmd
dagger call publishimage \
  --source=./my-app \
  --username=myusername \
  --password=env:DOCKER_PASSWORD \
  --repository=myorg/myapp \
  --tag=v1.0.0
```