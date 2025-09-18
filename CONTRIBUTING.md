# Contributing to GenKit Plugin for VolcEngine

Thank you for your interest in contributing to the GenKit Plugin for VolcEngine! We welcome contributions from the community and appreciate your help in making this project better.

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [How to Contribute](#how-to-contribute)
- [Pull Request Process](#pull-request-process)
- [Coding Standards](#coding-standards)
- [Testing Guidelines](#testing-guidelines)
- [Documentation](#documentation)
- [Reporting Issues](#reporting-issues)
- [Community](#community)

## Code of Conduct

This project adheres to a code of conduct that we expect all contributors to follow. Please be respectful and constructive in all interactions.

## Getting Started

### Prerequisites

Before you begin, ensure you have the following installed:

- Go 1.24.1 or higher
- Git
- A VolcEngine API key for testing

### Fork and Clone

1. Fork the repository on GitHub
2. Clone your fork locally:
   ```bash
   git clone https://github.com/YOUR_USERNAME/genkit-plugin-volcengine.git
   cd genkit-plugin-volcengine
   ```

3. Add the upstream repository:
   ```bash
   git remote add upstream https://github.com/ipfans/genkit-plugin-volcengine.git
   ```

## Development Setup

1. **Install dependencies:**
   ```bash
   go mod download
   ```

2. **Set up environment variables:**
   ```bash
   export VOLCENGINE_API_KEY="your_test_api_key"
   ```

3. **Verify the setup:**
   ```bash
   go build
   go test ./...
   ```

4. **Run the example:**
   ```bash
   cd example
   go run main.go
   ```

## How to Contribute

### Types of Contributions

We welcome various types of contributions:

- 🐛 **Bug fixes**
- ✨ **New features**
- 📚 **Documentation improvements**
- 🧪 **Test coverage improvements**
- 🔧 **Code refactoring**
- 🌐 **Translation and localization**

### Before You Start

1. **Check existing issues** to see if your idea or bug report already exists
2. **Create an issue** if you're planning a significant change
3. **Discuss your approach** in the issue before starting work

## Pull Request Process

### 1. Create a Feature Branch

```bash
git checkout -b feature/your-feature-name
# or
git checkout -b fix/your-bug-fix
```

### 2. Make Your Changes

- Follow the [coding standards](#coding-standards)
- Add tests for new functionality
- Update documentation as needed
- Ensure all tests pass

### 3. Commit Your Changes

Use clear, descriptive commit messages:

```bash
git commit -m "feat: add support for new model configuration"
git commit -m "fix: resolve streaming response issue"
git commit -m "docs: update API documentation"
```

### 4. Push and Create Pull Request

```bash
git push origin your-branch-name
```

Then create a pull request on GitHub with:

- **Clear title** describing the change
- **Detailed description** of what was changed and why
- **Reference to related issues** (e.g., "Fixes #123")
- **Screenshots or examples** if applicable

### 5. Code Review Process

- Maintainers will review your PR
- Address any feedback or requested changes
- Once approved, your PR will be merged

## Coding Standards

### Go Code Style

- Follow standard Go formatting (`go fmt`)
- Use meaningful variable and function names
- Add comments for exported functions and types
- Keep functions focused and concise

### Code Quality Tools

Run these tools before submitting:

```bash
# Format code
go fmt ./...

# Vet code
go vet ./...

# Run linter (if available)
golangci-lint run

# Run tests
go test ./...
```

### Project Structure

- `volcengine.go` - Main plugin implementation
- `models.go` - Model definitions and capabilities
- `generate.go` - Request/response handling
- `example/` - Example usage
- `*_test.go` - Test files

## Testing Guidelines

### Writing Tests

- Write unit tests for new functions
- Include integration tests for complex features
- Use table-driven tests when appropriate
- Mock external dependencies

### Test Structure

```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name     string
        input    InputType
        expected OutputType
        wantErr  bool
    }{
        // test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test implementation
        })
    }
}
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -run TestFunctionName
```

## Documentation

### Code Documentation

- Document all exported functions and types
- Use Go doc conventions
- Include usage examples in comments

### README Updates

- Update README.md if adding new features
- Add examples for new functionality
- Update supported models list if applicable

### API Documentation

- Keep function signatures documented
- Update configuration options
- Add troubleshooting entries for new features

## Reporting Issues

### Bug Reports

When reporting bugs, please include:

- **Go version** and operating system
- **Plugin version** or commit hash
- **Steps to reproduce** the issue
- **Expected behavior** vs actual behavior
- **Error messages** or logs
- **Minimal code example** that reproduces the issue

### Feature Requests

For feature requests, please provide:

- **Clear description** of the feature
- **Use case** and motivation
- **Proposed API** or interface (if applicable)
- **Alternatives considered**

### Issue Template

```markdown
**Bug Description**
A clear description of what the bug is.

**To Reproduce**
Steps to reproduce the behavior:
1. Initialize plugin with '...'
2. Call function '...'
3. See error

**Expected Behavior**
What you expected to happen.

**Environment**
- Go version: [e.g., 1.24.1]
- OS: [e.g., macOS, Linux, Windows]
- Plugin version: [e.g., v1.0.0]

**Additional Context**
Any other context about the problem.
```

## Community

### Getting Help

- 📖 Check the [documentation](README.md)
- 🐛 Search [existing issues](https://github.com/ipfans/genkit-plugin-volcengine/issues)
- 💬 Create a new issue for questions

### Recognition

Contributors will be recognized in:

- Release notes for significant contributions
- README acknowledgments
- GitHub contributor list

## Development Tips

### Useful Commands

```bash
# Check code formatting
gofmt -d .

# Run linter
golangci-lint run

# Generate documentation
go doc -all

# Profile performance
go test -bench=. -benchmem
```

### Environment Setup

Create a `.env` file for development:

```bash
VOLCENGINE_API_KEY=your_development_key
LOG_LEVEL=debug
```

### IDE Configuration

Recommended VS Code extensions:

- Go (official Go extension)
- golangci-lint
- GitLens

## Questions?

If you have any questions about contributing, please:

1. Check the [FAQ](README.md#troubleshooting) first
2. Search existing issues
3. Create a new issue with the `question` label

Thank you for contributing to GenKit Plugin for VolcEngine! 🚀