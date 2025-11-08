# Contributing to Go Template

Thank you for your interest in contributing to this project! 

## How to Contribute

1. **Fork the Repository**
   - Fork this repository to your GitHub account

2. **Create a Branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Make Your Changes**
   - Write clean, readable code
   - Follow Go best practices and conventions
   - Add tests for new features
   - Update documentation as needed

4. **Test Your Changes**
   ```bash
   make test
   make lint
   ```

5. **Commit Your Changes**
   ```bash
   git commit -m "Add: description of your changes"
   ```
   
   Use conventional commit messages:
   - `Add:` for new features
   - `Fix:` for bug fixes
   - `Update:` for changes to existing features
   - `Remove:` for removed features
   - `Refactor:` for code refactoring
   - `Docs:` for documentation changes

6. **Push to Your Fork**
   ```bash
   git push origin feature/your-feature-name
   ```

7. **Open a Pull Request**
   - Navigate to the original repository
   - Click "New Pull Request"
   - Provide a clear description of your changes

## Code Style

- Follow standard Go formatting (use `gofmt` and `goimports`)
- Write clear, descriptive variable and function names
- Add comments for complex logic
- Keep functions small and focused

## Testing

- Write unit tests for new functionality
- Ensure all tests pass before submitting PR
- Aim for high test coverage

## Questions?

Feel free to open an issue if you have any questions!
