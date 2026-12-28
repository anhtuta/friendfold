# Sourced by the root Makefile, from the repo root: loads .env into the
# environment of one recipe. POSIX sh.
#
# Lines are NAME=value, read literally and never run. A name with an empty value
# is skipped, so its default still applies. A variable that is already set, in
# the shell or as `make target NAME=value`, wins over the file.
if [ -f .env ]; then
	env_cr=$(printf '\r')
	while IFS= read -r env_line || [ -n "$env_line" ]; do
		env_line=${env_line%"$env_cr"}
		case $env_line in
		\#* | [0-9]* | =*) continue ;;
		*=*) ;;
		*) continue ;;
		esac
		env_name=${env_line%%=*}
		env_value=${env_line#*=}
		case $env_name in
		*[!A-Za-z0-9_]*) continue ;;
		esac
		case $env_value in
		\"*\")
			env_value=${env_value#\"}
			env_value=${env_value%\"}
			;;
		\'*\')
			env_value=${env_value#\'}
			env_value=${env_value%\'}
			;;
		esac
		[ -n "$env_value" ] || continue
		eval "env_current=\${$env_name-}"
		[ -n "$env_current" ] || export "$env_name=$env_value"
	done <.env
fi
