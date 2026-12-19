# The crash record

What a sender in any language writes for a crash, so that a store counts and
alerts on the same thing whatever sent it. The Go sender is `crash.go`.

## The record

An OTLP log record, sent as any other:

| Field | Value |
|---|---|
| `time_unix_nano`, `observed_time_unix_nano` | when the sender learned of the crash |
| `severity_number` | 21 |
| `severity_text` | `FATAL` |
| `body` | a string: the type, `: `, the message |

## The attributes

| Name | Type | Present | Value |
|---|---|---|---|
| `exception.type` | string | always | the kind of end, below |
| `exception.message` | string | always | one line that says it |
| `crash.fingerprint` | string | always | 32 lowercase hexadecimal digits, below |
| `exception.stacktrace` | string | when the runtime printed something | what it printed, as it printed it, from its start |
| `crash.stacktrace.cut` | int | when part of that text was left out | how many bytes were |
| `crash.signal` | string | when a signal ended the program and the sender is told | the signal's name, `SIGKILL` |
| `process.exit.code` | int | when the program exited and the sender is told | its exit code |
| `process.pid` | int | when the sender knows it | the number of the process that crashed |

A record that has `crash.fingerprint` is a crash, and no other record has it.

**The type** is the runtime's own word for the end, with no space in it:
`panic`, the name of an exception's class, the name of a signal the runtime
reported. Go's `fatal error` is the one type with a space. Where the runtime
printed nothing, the type is `signal` and the message `killed by ` and the
signal's name, or the type is `status` and the message `exited with ` and the
status, for a platform that ends a faulting program with a status and no
signal (Windows): the status is written as `0x` and lowercase hexadecimal
digits, `0xc0000005`.

**The message** is one line, of 1024 bytes at most. A longer one is cut
before the first character that would pass 1024 bytes, never inside one.

**The stack trace** is 65536 bytes at most. A longer text is cut after the
last end of line within that length, or where there is none before the first
character that would pass it. `crash.stacktrace.cut` counts what follows the
cut, and what the sender did not have of the text in the first place.

## The fingerprint

Two crashes at the same place in the code have the same fingerprint; a store
counts by it. It is made of the type and the frames, and of nothing else: not
the message, which holds values.

1. Take the type.
2. Take the frames, the first 64 of them. When there is none, take one line
   in their place: the signal's name or the status, as in the message above,
   or an empty line when neither is known.
3. Join the type and what step 2 gave with a line feed (`\n`) between each
   two, none at the end, as UTF-8.
4. The fingerprint is the first 16 bytes of the SHA-256 of that, in lowercase
   hexadecimal.

### What a frame is

The name of a function on the stack of the thread of execution that crashed
(a goroutine, a thread, a task), from where it crashed outwards. One frame a
function call.

- The name is the fullest the language has for the function, with what it
  belongs to: its package or module, its type. A function with no name has
  the language's own mark for one, the same on every run.
- Nothing that varies from one run or one build of the same source to the
  next: no arguments, no addresses, no file, no line, no column, no number of
  a thread.
- Nothing of how the crash was met. The functions of the runtime that raised
  the failure, and those that stand between it and a handler that caught it,
  are left out: the same fault has the same frames whether it ended the
  program or was caught and reported.
- No line feed in a name.

The Go sender takes the first goroutine the runtime printed. It leaves out
every frame up to the runtime's `panic`, and the frames of package `runtime`
that come first after it. The goroutine's last line, `created by` and a
function, is a frame as it is printed, without the goroutine's number.

## Test cases

[`crash-fingerprints.json`](crash-fingerprints.json) is a list of cases. Each
has a `type`, the `frames`, `how` the program ended (the signal's name or the
status, empty when not known), and the `fingerprint` they must give.

The tests of this repository hold the Go sender to them
(`TestTheFingerprintsOfTheContract` in `internal/conformance/crash_test.go`).
