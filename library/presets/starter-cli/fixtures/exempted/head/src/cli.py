"""The command line of the habit tracker."""


# bondstone: CMD-add
def cmd_add(args, habits):
    return habits.run("add", args)


# bondstone: CMD-log
def cmd_log(args, store):
    return store.run("log", args)
