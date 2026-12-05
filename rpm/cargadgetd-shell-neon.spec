%global _missing_build_ids_terminate_build 0

Name:           cargadgetd-shell-neon
Version:        0.0.1
Release:        2
Summary:        Cargadgetd neon home shell
Group:          Applications/System
License:        MIT
Source0:        %{name}-%{version}.tar.bz2
BuildRequires:  golang
BuildRequires:  gcc
Requires:       cargadgetd-plugin-maps

%description
Neon shell babyyyyyyy


%prep
%setup -q


%build
set -eu
export GOTOOLCHAIN=local
export GO111MODULE=on
export GOPROXY=off
export CGO_ENABLED=1
mkdir -p _out
go build -mod=vendor -buildvcs=false -buildmode=c-shared -ldflags "-s -w" \
    -o _out/libcargadgetd_shell_neon.so .


%install
set -eu
rm -rf %{buildroot}
install -d %{buildroot}/usr/lib/cargadgetd/plugins
install -m 755 _out/libcargadgetd_shell_neon.so %{buildroot}/usr/lib/cargadgetd/plugins/libcargadgetd_shell_neon.so


%files
%defattr(-,root,root,-)
%dir /usr/lib/cargadgetd
%dir /usr/lib/cargadgetd/plugins
/usr/lib/cargadgetd/plugins/libcargadgetd_shell_neon.so
