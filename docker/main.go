package docker

import (
	"context"
	"fmt"
	"strings"
)

type DockerPublisher struct{}

// BuildAndPublish builds a Docker image from a Dockerfile and publishes it to Docker Hub
func (m *DockerPublisher) BuildAndPublish(
	ctx context.Context,
// Source directory containing the Dockerfile
	source *Directory,
// Docker Hub registry (default: docker.io)
// +optional
// +default="docker.io"
	registry string,
// Docker Hub username
	username string,
// Docker Hub password or access token
	password *Secret,
// Repository name (e.g., "myorg/myapp")
	repository string,
// Image tag (default: "latest")
// +optional
// +default="latest"
	tag string,
// Path to Dockerfile relative to source directory (default: "./Dockerfile")
// +optional
// +default="./Dockerfile"
	dockerfile string,
// Build context path relative to source directory (default: ".")
// +optional
// +default="."
	context string,
// Build arguments to pass to docker build
// +optional
	buildArgs []string,
// Target stage in multi-stage Dockerfile
// +optional
	target string,
// Platform to build for (e.g., "linux/amd64,linux/arm64")
// +optional
	platform []string,
) (string, error) {
	// Validate inputs
	if registry == "" {
		registry = "docker.io"
	}
	if tag == "" {
		tag = "latest"
	}
	if dockerfile == "" {
		dockerfile = "./Dockerfile"
	}
	if context == "" {
		context = "."
	}

	// Construct full image name
	var imageName string
	if registry == "docker.io" {
		imageName = fmt.Sprintf("%s:%s", repository, tag)
	} else {
		imageName = fmt.Sprintf("%s/%s:%s", registry, repository, tag)
	}

	// Start with the build context
	buildContext := source.Directory(context)

	// Build the container image
	container := dag.Container().Build(buildContext, ContainerBuildOpts{
		Dockerfile: dockerfile,
		BuildArgs:  convertBuildArgs(buildArgs),
		Target:     target,
	})

	// If platform is specified, we need to handle multi-platform builds
	if len(platform) > 0 {
		return m.buildAndPublishMultiPlatform(ctx, buildContext, dockerfile, imageName, username, password, buildArgs, target, platform)
	}

	// Publish the image to the registry
	publishedRef, err := container.
		WithRegistryAuth(registry, username, password).
		Publish(ctx, imageName)

	if err != nil {
		return "", fmt.Errorf("failed to publish image: %w", err)
	}

	return publishedRef, nil
}

// BuildOnly builds a Docker image without publishing
func (m *DockerPublisher) BuildOnly(
	ctx context.Context,
// Source directory containing the Dockerfile
	source *Directory,
// Path to Dockerfile relative to source directory (default: "./Dockerfile")
// +optional
// +default="./Dockerfile"
	dockerfile string,
// Build context path relative to source directory (default: ".")
// +optional
// +default="."
	context string,
// Build arguments to pass to docker build
// +optional
	buildArgs []string,
// Target stage in multi-stage Dockerfile
// +optional
	target string,
) *Container {
	if dockerfile == "" {
		dockerfile = "./Dockerfile"
	}
	if context == "" {
		context = "."
	}

	buildContext := source.Directory(context)

	return dag.Container().Build(buildContext, ContainerBuildOpts{
		Dockerfile: dockerfile,
		BuildArgs:  convertBuildArgs(buildArgs),
		Target:     target,
	})
}

// PublishImage publishes a pre-built container to a registry
func (m *DockerPublisher) PublishImage(
	ctx context.Context,
// Container to publish
	container *Container,
// Docker Hub registry (default: docker.io)
// +optional
// +default="docker.io"
	registry string,
// Docker Hub username
	username string,
// Docker Hub password or access token
	password *Secret,
// Repository name (e.g., "myorg/myapp")
	repository string,
// Image tag (default: "latest")
// +optional
// +default="latest"
	tag string,
) (string, error) {
	if registry == "" {
		registry = "docker.io"
	}
	if tag == "" {
		tag = "latest"
	}

	var imageName string
	if registry == "docker.io" {
		imageName = fmt.Sprintf("%s:%s", repository, tag)
	} else {
		imageName = fmt.Sprintf("%s/%s:%s", registry, repository, tag)
	}

	publishedRef, err := container.
		WithRegistryAuth(registry, username, password).
		Publish(ctx, imageName)

	if err != nil {
		return "", fmt.Errorf("failed to publish image: %w", err)
	}

	return publishedRef, nil
}

// GetImageDigest returns the digest of a built container
func (m *DockerPublisher) GetImageDigest(
	ctx context.Context,
// Container to get digest from
	container *Container,
) (string, error) {
	return container.Digest(ctx)
}

// buildAndPublishMultiPlatform handles multi-platform builds
func (m *DockerPublisher) buildAndPublishMultiPlatform(
	ctx context.Context,
	buildContext *Directory,
	dockerfile string,
	imageName string,
	username string,
	password *Secret,
	buildArgs []string,
	target string,
	platforms []string,
) (string, error) {
	var containers []*Container

	for _, platform := range platforms {
		container := dag.Container(ContainerOpts{Platform: Platform(platform)}).
			Build(buildContext, ContainerBuildOpts{
				Dockerfile: dockerfile,
				BuildArgs:  convertBuildArgs(buildArgs),
				Target:     target,
			})
		containers = append(containers, container)
	}

	// Create a multi-platform manifest and publish
	publishedRef, err := dag.Container().
		WithRegistryAuth("docker.io", username, password).
		Publish(ctx, imageName, ContainerPublishOpts{
			PlatformVariants: containers,
		})

	if err != nil {
		return "", fmt.Errorf("failed to publish multi-platform image: %w", err)
	}

	return publishedRef, nil
}

// convertBuildArgs converts string slice to map for BuildArgs
func convertBuildArgs(args []string) []BuildArg {
	var buildArgs []BuildArg
	for _, arg := range args {
		parts := strings.SplitN(arg, "=", 2)
		if len(parts) == 2 {
			buildArgs = append(buildArgs, BuildArg{
				Name:  parts[0],
				Value: parts[1],
			})
		}
	}
	return buildArgs
}