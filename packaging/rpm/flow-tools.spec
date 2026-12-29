Name:           flow-tools
Version:        __VERSION__
Release:        1%{?dist}
Summary:        Companion CLI tools for the Flow ETL Platform
License:        MIT
URL:            https://github.com/etl-madness/flow-tools

%description
Companion command-line tools for the Flow ETL Platform:
ssis2flow, crypto_tool, and db_importer.

%install
mkdir -p %{buildroot}/usr/local/bin
install -m 0755 %{_sourcedir}/ssis2flow %{buildroot}/usr/local/bin/ssis2flow
install -m 0755 %{_sourcedir}/crypto_tool %{buildroot}/usr/local/bin/crypto_tool
install -m 0755 %{_sourcedir}/db_importer %{buildroot}/usr/local/bin/db_importer

%files
/usr/local/bin/ssis2flow
/usr/local/bin/crypto_tool
/usr/local/bin/db_importer
