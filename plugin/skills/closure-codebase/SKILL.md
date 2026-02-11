---
name: closure-codebase
description: Patterns and conventions for Google Closure Compiler JavaScript codebases
---

# Working with Google Closure Compiler Codebases

This project uses the **Google Closure Compiler** module system. Understanding these patterns is essential for navigating and modifying the code.

## Module System

### `goog.provide` — Declaring a namespace

A file declares what namespace it provides:

```javascript
goog.provide('my.app.User');
```

This establishes `my.app.User` as a namespace. The file must then define it:

```javascript
/**
 * @constructor
 * @param {string} name
 */
my.app.User = function(name) {
  this.name = name;
};
```

### `goog.require` — Importing a dependency

A file declares what namespaces it depends on:

```javascript
goog.require('my.app.User');
```

After this, `my.app.User` is available in the file. There are no destructured imports or aliases — the fully qualified name (FQN) is used directly.

## Key Patterns

### One `goog.provide` per file
Each file typically provides exactly one namespace. The file path often mirrors the namespace (e.g., `my/app/user.js` provides `my.app.User`).

### Fully Qualified Names (FQN)
All references use the full dotted path. There are no short aliases:

```javascript
var user = new my.app.User('Alice');  // always the full FQN
```

### Prototype methods
Methods are defined on the prototype using the FQN:

```javascript
my.app.User.prototype.getName = function() {
  return this.name;
};
```

### Static methods and constants
Static members are assigned directly on the namespace:

```javascript
my.app.User.MAX_NAME_LENGTH = 100;

my.app.User.create = function(name) {
  return new my.app.User(name);
};
```

### Enums
Enums are objects assigned to the namespace:

```javascript
/** @enum {string} */
my.app.UserRole = {
  ADMIN: 'admin',
  USER: 'user'
};
```

## Navigation Tips

- To find the definition of `my.app.User`, search for `goog.provide('my.app.User')`.
- To find all usages of a namespace, search for `my.app.User` across `.js` files.
- To find all methods on a class, search for `my.app.User.prototype.`.
- To find all static members, search for `my.app.User.` (excluding `.prototype.`).

## MCP Tools Available

When the `closure-mcp` server is running, you can use these tools:

- **`lookup_symbol`** — Find where a symbol is defined by its FQN
- **`list_file_symbols`** — List all symbols defined in a file
- **`search_symbols`** — Search symbols by substring match
- **`list_children`** — Find direct children of a namespace (methods, constants, etc.)
