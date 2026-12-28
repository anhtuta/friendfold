# Sourced by the root Makefile, from the repo root: loads .env into the
# environment of one recipe. POSIX sh.
#
# Lines are NAME=value, read literally and never run. `export NAME=value` works
# too, and an unquoted value ends at a # that follows a space. If a name is
# there twice, the last line wins. A name with an empty value is skipped, so its
# default still applies. A variable that is already set, in the shell or as
# `make target NAME=value`, wins over the file.
if [ -f .env ]; then
	env_cr=$(printf '\r')
	env_loaded=' ' # names set from the file, which a later line may replace
	while IFS= read -r env_line || [ -n "$env_line" ]; do
		env_line=${env_line%"$env_cr"}
		env_line=${env_line#export }
		case $env_line in
		# A name cannot start with a digit.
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
		\"*\"*)
			env_value=${env_value#\"}
			env_value=${env_value%%\"*}
			;;
		\'*\'*)
			env_value=${env_value#\'}
			env_value=${env_value%%\'*}
			;;
		*)
			env_value=${env_value%%[[:space:]]\#*}
			env_value=${env_value%"${env_value##*[![:space:]]}"}
			;;
		esac
		case $env_loaded in
		*" $env_name "*) ;;
		*)
			# Safe to eval: the name has only letters, digits and underscores.
			eval "env_current=\${$env_name-}"
			[ -z "$env_current" ] || continue
			;;
		esac
		if [ -n "$env_value" ]; then
			export "$env_name=$env_value"
			env_loaded="$env_loaded$env_name "
		else
			unset "$env_name"
		fi
	done <.env
fi
