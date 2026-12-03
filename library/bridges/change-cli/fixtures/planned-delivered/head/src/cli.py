"""The command line of the habit tracker."""


# bondstone: CMD-export
def cmd_export(args, store):
    return store.run("export", args)
