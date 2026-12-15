# Contract: texts of sources

The texts that the requirements and the references leave open. `<source>` is a source named as REQ-CMP-008 says, `<12>` the first 12 digits of a commit, `<place>` `the library` or `<source>`. Every diagnostic is `config.invalid` with a hint (REQ-OUT-005); none offers a fix.

## Configuration errors

| Where | Message | Hint |
| --- | --- | --- |
| an entry of `sources` without `git` or `ref` | `the source has no <key>; expected git, the URL of a git repository, and ref, a tag, a branch or a commit` | Add `<key>` to the entry. |
| `git` | `<value> is no URL of a git source; expected https, http, ssh, git or file, or <host>:<path>` (the value shown without user info) | Name the repository by one of these URLs; a local folder is named as `file://` and its absolute path. |
| `ref` | `<value> is no tag, branch or commit; expected the full id of a commit or a name that git allows` | — as the message says |
| `path` | `<value> is no folder of the source; expected a relative path with / and no . or ..` | — |
| a value that starts with `-` | `<key> starts with -, which git could read as an option` | — |
| a second entry of one source | `the source <source> is listed again in <the profile / the preset name>; expected each source once` | Remove one of the two entries. |
| an entry whose source has no pin | `the source <source> is not pinned; expected a pin in .bondstone/pins.yaml for each git source, which bondstone update writes` | that of a component that is not pinned |
| `path` of an entry whose commit lacks it | `<source> has no folder <path> at <12>` | Name a folder that the source holds at its ref, or run bondstone update once it holds one. |
| a symbolic link in a component of a source | as for the installed library (REQ-CMP-003) | as for the installed library |
| a submodule in a component of a source | `<file> is a submodule, which bondstone does not follow` | Keep the component's files in the source's own repository. |
| an entry naming a component pinned from another place | `the <kind> <name> is pinned from <place> and taken from <place>` | Run bondstone update, if the user agrees to take the component from there. |
| `pins.yaml`: a URL with user info | `pins hold no user name or password in a URL` | Delete .bondstone/pins.yaml and run bondstone update. |
| `pins.yaml`: a component pinned from a source that `sources` does not pin | `the <kind> <name> is pinned from <source>, which no entry of sources pins` | Delete .bondstone/pins.yaml and run bondstone update. |

## Environment errors

| When | Message | Hint |
| --- | --- | --- |
| a pinned commit not in the store | `source <source> is pinned at <12> but not fetched` | Run bondstone update --restore, which fetches what is pinned and moves no pin, or, if the user agrees to move the pins, bondstone update. |
| a component of a source at another version | `the <kind> <name> of <source> is pinned at <v> and found at <v>` | as above |
| a component of a source with other content | `the <kind> <name> <v> of <source> differs from its pin` | as above |
| several of these | `the git sources do not match the pins: ` and each, joined by `; ` | as above |
| `update`: a fetch that fails | `<source> could not be fetched: <git's lines without its closing advice, joined by spaces, without user info>` | Check that the URL reaches the repository with git ls-remote, with the credentials that git already has, and run bondstone update again. |
| `update`: a ref that names nothing | `<source>: the source has no tag, branch or commit <ref>` | Name a tag, a branch or a commit that the source has. |
| `update --restore`: a pinned commit it cannot fetch | `the commit <12> of <source> that is pinned cannot be fetched`, followed by `: ` and what git reported when a fetch failed | Only the user can agree to move the pin, with bondstone update. |
| `update`: the store cannot be written | `the folder of fetched sources cannot be written: <error>` | Make the git folder of the repository writable and run bondstone update again. |
| `pack test`: a fixture with a source | `the check of the fixture <name> cannot run: source <source> is not fetched, and a fixture never fetches` (a `config.invalid` at `head/.bondstone/profile.yaml`) | Take the components of a fixture from the repository or the installed library. |

## Lines

`update`, `update --restore` and `packs` write exactly the lines of REQ-CMP-008, REQ-CMP-010, REQ-CMP-013, CMD-update and CMD-packs. A refused name: `no component from outside the repository and no pin is named "<name>"`, hint `Run bondstone packs to list the components and the pins, and name one of them.`
