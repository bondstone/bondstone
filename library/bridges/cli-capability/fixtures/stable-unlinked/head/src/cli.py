"""The command line of the habit tracker."""


# bondstone: CMD-add
def cmd_add(args, store):
    return store.run("add", args)


# bondstone: CMD-remind
def cmd_remind(args, store):
    return store.run("remind", args)
