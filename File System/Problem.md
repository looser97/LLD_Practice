# Design an In-Memory File System (DSA + LLD Interview Problem)

## Overview

Design an **in-memory file system** similar to a simplified Linux/Unix file system.

The system should support creating directories and files, navigating the directory hierarchy, reading and writing file contents, and querying metadata.

The objective is to build a scalable, extensible object-oriented design while selecting efficient data structures for common file system operations.

---

# Functional Requirements

## 1. File System Structure

The file system contains:

- Directories
- Files

The root directory is represented by:

```text
/
```

Every node in the system has:

- `name`
- `path`
- `createdAt`
- `lastModifiedAt`

Directories can contain files and subdirectories.

Files cannot contain children.

---

## 2. Directory Operations

Support the following operations.

### Create Directory

```text
mkdir(path)
```

Example:

```text
mkdir("/home/user/docs")
```

Missing intermediate directories should be created only if explicitly supported by your design.

---

### List Directory

```text
ls(path)
```

Example output:

```text
docs
images
notes.txt
```

Entries should be returned in lexicographical order.

---

### Delete Directory

```text
deleteDirectory(path)
```

Behavior for deleting non-empty directories is left to your design.

---

## 3. File Operations

### Create File

```text
createFile(path)
```

---

### Write File

```text
writeFile(path, content)
```

Writing replaces the existing content.

---

### Append to File

```text
appendFile(path, content)
```

---

### Read File

```text
readFile(path)
```

Returns the file contents.

---

### Delete File

```text
deleteFile(path)
```

---

## 4. Navigation

Support:

```text
exists(path)
```

```text
isDirectory(path)
```

```text
isFile(path)
```

---

## 5. Metadata

Support:

```text
getMetadata(path)
```

Return:

- name
- size
- creation time
- last modified time
- file or directory

---

# Constraints

- Total nodes ≤ 1,000,000
- Maximum directory depth ≤ 1,000
- Queries ≤ 100,000

Aim for approximately:

| Operation | Target Complexity |
|------------|-------------------|
| Lookup by path | O(depth) |
| Create/Delete | O(depth) |
| Read file | O(file size) |
| List directory | O(n log n) or better |

---

# Expectations

Your solution should demonstrate:

- Clean object-oriented design
- Proper inheritance/abstractions
- Efficient tree representation
- Good separation of responsibilities
- Extensible architecture

---

# Follow-up Questions

Your implementation should be flexible enough to support future requirements such as:

1. Move or rename files/directories.
2. Copy files and directories.
3. Search files by name.
4. Search files using wildcard patterns.
5. Support symbolic links.
6. Maintain file versions.
7. Undo delete.
8. Introduce user permissions (read/write/execute).
9. Add file locking for concurrent access.
10. Persist the file system to disk.
11. Expose operations through REST APIs.
12. Optimize memory usage for millions of files.

---

# Notes

- The entire file system is initially in-memory.
- You may assume a single root directory (`/`).
- Handle invalid paths gracefully.
- Focus on correctness, extensibility, and efficient data structures.
