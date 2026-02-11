# closure-ls

A language server for JavaScript codebases using Google Closure Compiler's classic `goog.provide`/`goog.require` style.

This is not a general-purpose JavaScript language server. It targets a specific pattern: global namespace definitions with JSDoc type annotations. Only a subset of the LSP specification is implemented.

## What is the classic Closure style?

In this pattern, namespaces are declared with `goog.provide` and dependencies with `goog.require`. Everything lives on the global object — there are no module exports or local bindings.

```js
// file: src/my/app/User.js
goog.provide('my.app.User');

goog.require('my.app.utils');

/**
 * @param {string} name
 * @param {number} age
 * @constructor
 */
my.app.User = function(name, age) {
  this.name = name;
  this.age = age;
};

/** @return {string} */
my.app.User.prototype.greet = function() {
  return my.app.utils.format('Hello, ' + this.name);
};
```

Since every symbol is referenced by its fully qualified name (e.g. `my.app.User`), the language server can resolve definitions by direct lookup without any module or alias resolution.

## Supported features

- Go-to-definition for dotted namespace references
- Function signature lookup via JSDoc annotations

## Neovim setup

Create `lsp/closure_ls.lua` in your Neovim config directory:

```lua
return {
  cmd = { "/path/to/closure-ls" },
  filetypes = { "javascript", "typescript", "javascriptreact", "typescriptreact" },
}
```

Then enable it in your config:

```lua
vim.lsp.enable("closure_ls")
```

## VSCode setup

### Install from .vsix

Download or build the `.vsix` package (see below), then install it in VSCode:

1. Open the command palette (`Ctrl+Shift+P` / `Cmd+Shift+P`)
2. Select **"Extensions: Install from VSIX..."**
3. Choose the `closure-ls-*.vsix` file

The extension activates automatically when you open a JavaScript file.

### Build the .vsix

Requires Go 1.24+ and Node.js.

```sh
make ext-package
```

This cross-compiles the `closure-ls` binary for macOS (arm64/amd64), Linux (amd64), and Windows (amd64), then packages everything into `editors/vscode/closure-ls-0.0.1.vsix`.

## Development

### Prerequisites

- Go 1.24+
- [air](https://github.com/air-verse/air) (optional, for live rebuild)

### Build

```sh
go build -o closure-ls .
```

### Test

```sh
go test ./...
```

### Live rebuild with air

Run `air` in the project root. It watches for Go file changes and rebuilds the binary to `./tmp/closure-ls`. It does not run the server — point your editor's LSP config to the built binary and restart the LSP client to pick up changes.

```sh
air
```
