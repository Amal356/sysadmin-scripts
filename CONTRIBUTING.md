# Contributing Guide

Thank you for your interest in contributing to this project!

## How to Contribute

### Reporting Issues

If you find a bug or have a suggestion:

1. Check if the issue already exists
2. Create a new issue with:
   - Clear title
   - Detailed description
   - Steps to reproduce (for bugs)
   - Expected vs actual behavior
   - Environment details (OS, Python/Go version)

### Submitting Changes

1. **Fork the repository**
2. **Create a branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Make your changes**
   - Follow the existing code style
   - Add comments for complex logic
   - Test your changes

4. **Commit your changes**
   ```bash
   git commit -m "Add: Description of your changes"
   ```

5. **Push to your fork**
   ```bash
   git push origin feature/your-feature-name
   ```

6. **Create a Pull Request**
   - Describe what you changed and why
   - Reference any related issues

## Code Style Guidelines

### Python
- Follow PEP 8
- Use descriptive variable names
- Add docstrings to functions
- Maximum line length: 100 characters

### Shell
- Use `#!/bin/bash` shebang
- Quote variables: `"$variable"`
- Check command existence before use
- Add comments for complex operations

### Go
- Follow Go conventions
- Use `gofmt` to format code
- Handle errors explicitly
- Add comments for exported functions

## Testing

Before submitting:

```bash
# Test Python scripts
python -m py_compile python/*.py

# Test Shell scripts
bash -n shell/*.sh

# Test Go programs
cd go && go build ./...

# Run functional tests
bash test_scripts.sh python
bash test_scripts.sh shell
bash test_scripts.sh go
```

## Adding New Exercises

If adding a new exercise:

1. Implement in all three languages (Python, Shell, Go)
2. Update README.md with usage instructions
3. Add tests to test_scripts.sh
4. Update TESTING.md with test cases
5. Ensure consistent behavior across implementations

## Questions?

Feel free to open an issue for any questions or clarifications.
