# Adds `make help` to list targets and groups
# Add help per target: `target: ... ## Help message for 'target'`
# Group targets with with and section of your makefile with: `##@ Group Name`
# The target is `_help`, and can be used as-is, or better, invoked from for own target called whatever you like.
##########################################
_help:
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m\033[0m\n"} /^[$$()% 0-9a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

#
# https://gist.github.com/prwhite/8168133
# Looks for better solutions here. N different targets could nbe defined here, letting the user choose