/*
Package fsvar builds FreeSWITCH channel variables from untrusted input.

Variables are kept in two layers. User variables are added with AddUser and get
the usr_ prefix unless their name is allowed by the Policy. Server variables are
set with SetSystem or SetConst and always override user variables, regardless of
call order. Names are compared case-insensitively.

Values passed to AddUser and SetSystem that contain dial-string metacharacters,
variable expansion syntax or control characters are rejected rather than
escaped. SetConst accepts only untyped constants and rejects only control
characters.

Use Map for structured transports and DialString for originate and bridge
commands. ValidateDestination checks a dial-string destination, and SanitizeName
makes a display name safe to use as a value.

The package does not perform authorization, does not protect strings assembled
outside of it, and cannot control how a dialplan later uses usr_ variables.

Variables is safe for concurrent use and must not be copied after first use.
*/
package fsvar
