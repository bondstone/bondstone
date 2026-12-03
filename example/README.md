# Example: a solo habit tracker

The example of section 17 of [the design](../docs/design.md): a repository of its own, which the tests of bondstone check (scenarios 1 to 6). It uses `adr`, `capability` and `adr-capability` from the installed library, and two components of its own in `.bondstone/`: a discovery pack (an opportunity solution tree) and a bridge that hands a committed solution over to a capability.

Keep it as section 17 describes it: a test that needs more changes a copy, never this folder. Its views are not committed yet; `bondstone gen` writes them once it exists, and so are the pins of the library's components, which `bondstone update` writes.
