# Specifications

## Requirements

1.  **POSIX strftime support**: The `-format` CLI argument should accept POSIX `strftime` style format strings.
2.  **Portability**: The tool must work identically on Linux and Windows. This requires using a pure Go implementation for `strftime` to avoid `cgo` dependencies.
3.  **Rename Once**: Each newly created file should be renamed exactly once.
4.  **No Timestamp Check**: The previous check that prevented renaming if the filename already contained a timestamp-like suffix should be removed. Instead, the tool must ensure it does not enter an infinite renaming loop.
5.  **Cache existing files**: When launched, cache all existing filenames in the target directory.
6.  **Prevent re-renaming recreated files**: When a create and rename event is detected, add the "after renamed" filename to the cache before performing the rename. Only rename files that are not in the cache. This prevents files that were deleted and then recreated from being renamed.
7.  **File limit**: If the directory contains more than 1000 files (or reaches 1000 files after creation), output a message to the console and exit.
