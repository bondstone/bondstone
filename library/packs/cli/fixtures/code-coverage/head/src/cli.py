"""The command line of the habit tracker."""


# bondstone: CMD-add
def cmd_add(args, store):
    return store.run("add", args)


# bondstone: CMD-export
def cmd_export(args, store):
    return store.run("export", args)
