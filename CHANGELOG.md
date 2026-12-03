# Changelog

## v0.0.1-preview.4 - 2026-12-3

### Changed

- Updated the API client to the current OpenAPI specification.
- Workspaces require `deployment_scope` (`Geographical` or `Regional`); changing it requires replacement. The API does not return scope, so import cannot discover it and remote scope drift is not observable.
- Auto-scale profiles support `default.auto_scale_method` (`Dynamic` or `PowerManagement`), inherited by dynamic host pools.
- Personal auto-shrink configurations require `session_type` (`All` or `Active`).
- Scripted-action profile triggers support `on_failure` (`None`, `DrainMode`, or `DrainModeAndRestrictAutoscale`).
- RDP profiles accept empty `settings`.
- Host-pool assignment lookup handles nullable target IDs without matching global-pool assignments.
- Host-pool VM deployment reads and updates handle nullable response fields, including dedicated-host IDs.
- Auto-scale data-source personal-grow/shrink outputs are nested objects. Auto-heal rules use `auto_heal.configs`; the unsupported singular `config` output was removed.
- Dynamic host-pool creation retains the deprecated conversion endpoint because this specification documents no replacement.

## v0.0.1-preview.1 - 2026-09-21

Initial preview release of the Nerdio Manager for Enterprise Terraform provider.

### Managed objects

- Workspaces and infrastructure: `nme_workspace`, `nme_linked_resource_group`, and `nme_linked_network`.
- Host pools and scaling: `nme_static_host_pool`, `nme_dynamic_host_pool`, and `nme_auto_scale_profile`.
- Configuration profiles: `nme_fslogix_profile`, `nme_fslogix_default_profile`, `nme_rdp_profile`, `nme_rdp_default_profile`, and `nme_vm_deployment_profile`.
- Automation and access: `nme_scripted_action`, `nme_scripted_action_group`, `nme_scripted_action_profile`, and `nme_user_assignment`.

### AVD management coverage

- Static and dynamic host pool lifecycle, core AVD properties, auto-scale, RDP and FSLogix settings, VM deployment, session timeouts, scripted actions, usage tracking, workspaces, linked infrastructure, and RBAC assignments.
- Data sources can read supported existing objects. Linked subscriptions and Active Directory configurations are lookup-only; existing host pools do not have data sources.

### Preview limitations

- Changes to workspaces, linked resource groups, and linked networks recreate the resource because the NME API does not support in-place updates.
- Host pool `active_directory`, `backup`, `console_connect`, and `tags` settings expose preliminary subsets of their corresponding NME UI areas and are subject to change.
- Session host lifecycle, application and app-group assignments, schedules, monitoring integrations, and other declarative AVD areas are not yet supported.
- One-off operations such as power actions, reimage, run script, clone, convert, drain, disconnect, and logoff remain in the NME UI or API by design.

See the [AVD coverage matrix](AVD-COVERAGE.md) for complete capability details.
