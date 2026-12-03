"""The command line of the habit tracker."""


# bondstone: CMD-add
def cmd_add(args, store):
    try:
        return store.run("add", args)
    except ValueError as error:
        print(f"error: {error}")
        return 1


# bondstone: CMD-log
def cmd_log(args, store):
    return store.run("log", args)
