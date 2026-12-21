"""The command line of the habit tracker."""


# bondstone: CMD-add
def cmd_add(args, store):
    return store.run("add", args)


# bondstone: CMD-log
def cmd_log(args, store):
    return store.run("log", args)


# bondstone: CMD-export
def cmd_export(args, store):
    return store.run("export", args)
