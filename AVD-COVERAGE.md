# NME Terraform Provider vs. AVD Management UI — Coverage Gap Matrix

## 1. Overview

### Legend

| Status | Meaning |
|--------|---------|
| ✅ Covered | Capability is fully manageable via a provider resource (create/read/update/delete as applicable). |
| 🟡 Partial | Capability is partially exposed — e.g. read-only, create/delete without in-place update, or a subset of the UI tab's settings. |
| ❌ Missing | No provider resource or data source maps to this capability. |
| ⚪ Out of scope | Not applicable to a declarative Terraform provider (imperative one-off or read-only operational action); expected to remain in the UI / API. |

### Cross-cutting concepts

- **Recreate-on-update:** Some resources have no update operation in the NME API. In Terraform this
  means any change to a managed attribute forces the resource to be **destroyed and recreated**
  rather than updated in place. This is called out per capability below.
- **Preliminary config subsets:** Several host pool settings are exposed as sub-objects on the host
  pool resource but do **not** yet cover the full breadth of the corresponding UI tab. These are
  **preliminary and subject to change** as the provider matures.
- **Imperative actions out of scope:** The Terraform provider is **declarative** — it manages desired
  end-state. One-off imperative operations (power actions, reimage, run-script, clone, convert, send
  message, etc.) are **out of scope for a Terraform provider** by design and are expected to remain
  in the UI / API.

---

## 2. Provider Surface Summary

### Resources (15)

| Resource | C | R | U | D | Notes |
|----------|:-:|:-:|:-:|:-:|-------|
| `nme_workspace` | ✅ | ✅ | 🟡 | ✅ | No update in NME API → recreate-on-update. |
| `nme_static_host_pool` | ✅ | ✅ | ✅ | ✅ | Full CRUD. |
| `nme_dynamic_host_pool` | ✅ | ✅ | ✅ | ✅ | Full CRUD; requires auto-scale profile. |
| `nme_auto_scale_profile` | ✅ | ✅ | ✅ | ✅ | Full CRUD. |
| `nme_fslogix_profile` | ✅ | ✅ | ✅ | ✅ | Full CRUD. |
| `nme_fslogix_default_profile` | ✅ | ✅ | ✅ | ✅ | Singleton default selector. |
| `nme_rdp_profile` | ✅ | ✅ | ✅ | ✅ | Full CRUD. |
| `nme_rdp_default_profile` | ✅ | ✅ | ✅ | ✅ | Singleton default selector. |
| `nme_vm_deployment_profile` | ✅ | ✅ | ✅ | ✅ | Full CRUD. |
| `nme_scripted_action` | ✅ | ✅ | ✅ | ✅ | Full CRUD. |
| `nme_scripted_action_group` | ✅ | ✅ | ✅ | ✅ | Full CRUD. |
| `nme_scripted_action_profile` | ✅ | ✅ | ✅ | ✅ | Full CRUD. |
| `nme_user_assignment` | ✅ | ✅ | ✅ | ✅ | RBAC assignment. |
| `nme_linked_resource_group` | ✅ | ✅ | 🟡 | ✅ | No update in NME API → recreate-on-update. |
| `nme_linked_network` | ✅ | ✅ | 🟡 | ✅ | No update in NME API → recreate-on-update. |

### Data sources (15)

`nme_workspace`, `nme_auto_scale_profile`, `nme_fslogix_profile`, `nme_fslogix_default_profile`,
`nme_rdp_profile`, `nme_rdp_default_profile`, `nme_vm_deployment_profile`, `nme_scripted_action`,
`nme_scripted_action_group`, `nme_scripted_action_profile`, `nme_user_assignment`,
`nme_linked_subscription`, `nme_linked_resource_group`, `nme_linked_network`, `nme_ad_config`.

> No data source exists for host pools (static or dynamic).

---

## 3. Coverage Gap Matrix

### 3.1 Host Pool Lifecycle & Configuration (Properties tabs)

| UI capability | Provider mapping | Status | Status detail |
|---------------|------------------|:------:|---------------|
| Create host pool (pooled/personal) | `nme_static_host_pool` / `nme_dynamic_host_pool` | ✅ | — |
| Read host pool | resource read (no standalone data source) | 🟡 | Readable only through the managing resource; no data source to reference existing pools. |
| Delete host pool | resource delete | ✅ | — |
| Convert pooled ↔ personal | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| Clone host pool config | — | ⚪ | Imperative UI orchestration — out of scope for a declarative TF provider. |
| Manage app groups | — | ❌ | Not implemented. |
| WVD properties (load balancing, max sessions, desktop) | host pool attributes | ✅ | — |
| RDP settings | `nme_rdp_profile` + `nme_rdp_default_profile` / host pool sub-object | ✅ | — |
| Active Directory config | host pool `active_directory` (refs `nme_ad_config`) | 🟡 | Preliminary sub-object; does not cover the full AD tab. Subject to change. |
| FSLogix config | `nme_fslogix_profile` + `nme_fslogix_default_profile` / host pool sub-object | ✅ | — |
| Session timeouts | host pool `session_timeout` | ✅ | — |
| VM deployment settings | `nme_vm_deployment_profile` / host pool sub-object | ✅ | — |
| Scripted actions assignment | `nme_scripted_action_profile` / host pool sub-object | ✅ | — |
| Usage tracking | host pool `tracking` | ✅ | — |
| Business continuity / backup | host pool `backup` | 🟡 | Preliminary sub-object; does not cover the full backup tab. Subject to change. |
| ConsoleConnect | host pool `console_connect` | 🟡 | Preliminary sub-object; does not cover the full ConsoleConnect tab. Subject to change. |
| ControlUp integration | — | ❌ | Not implemented. |
| Monitoring & analytics (Sepago, RTI) | — | ❌ | Not implemented. |
| User self-service | — | ❌ | Not implemented. |
| App policies | — | ❌ | Not implemented. |
| Capacity extender | — | ❌ | Not implemented. |
| Tags | host pool `tags` | 🟡 | Preliminary sub-object; covers a subset of the tags tab. Subject to change. |
| Associate unmanaged VMs | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |

### 3.2 Session Host Management

| UI capability | Provider mapping | Status | Status detail |
|---------------|------------------|:------:|---------------|
| Create session host(s) | — | ❌ | Session host lifecycle is Not implemented. |
| Delete session host | — | ❌ | Session host lifecycle is Not implemented. |
| Reimage host | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| Power state (start/stop/restart) | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| List session hosts | — | ❌ | No data source for session hosts. |
| Activate / deactivate (drain) | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| Assign user (personal pool) | `nme_user_assignment` (RBAC only) | 🟡 | Provider covers RBAC role assignment, not personal-pool host-to-user assignment. |
| Lock / unlock VM | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| Associate VM to host | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| ConsoleConnect connection | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| Run script on hosts | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| Disconnect / log off / send message | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |

### 3.3 Auto-Scale

| UI capability | Provider mapping | Status | Status detail |
|---------------|------------------|:------:|---------------|
| Auto-scale profile CRUD | `nme_auto_scale_profile` | ✅ | — |
| Enable auto-scale (convert static → dynamic) | `nme_dynamic_host_pool` | ✅ | — |
| Update auto-scale config | `nme_dynamic_host_pool` / profile | ✅ | — |
| Read auto-scale config | resource read | ✅ | — |
| Profile assignments to host pool | via `nme_dynamic_host_pool` reference | 🟡 | Assignment is implicit through the dynamic host pool; no standalone assignment resource. |
| Per-host-pool override profiles | — | ❌ | Not implemented. |
| Auto-scale history | — | ⚪ | Read-only operational history — out of scope for a declarative TF provider. |
| Force-start auto-scale | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |

### 3.4 Assignments · Tags · Apps · Sessions · Schedules

| UI capability | Provider mapping | Status | Status detail |
|---------------|------------------|:------:|---------------|
| Assign / unassign users & groups to app groups | — | ❌ | Not implemented. |
| Tags management | host pool `tags` (subset) | 🟡 | Preliminary sub-object; covers a subset of the tags tab. Subject to change. |
| Remote apps | — | ❌ | Not implemented. |
| App attach (MSIX) | — | ❌ | Not implemented. |
| Installed apps discovery | — | ⚪ | Read-only discovery — out of scope for a declarative TF provider. |
| Deploy apps to host pool / hosts | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| User sessions (list / disconnect / logoff) | — | ⚪ | Imperative one-off operation — out of scope for a declarative TF provider. |
| Reimage schedule | — | ❌ | Not implemented. |
| Script-execution schedule | — | ❌ | Not implemented. |
| Get schedules | — | ❌ | Not implemented. |

### 3.5 Workspaces · Linked Resources · Shared Profiles

| UI capability | Provider mapping | Status | Status detail |
|---------------|------------------|:------:|---------------|
| Workspace create/read/delete | `nme_workspace` (+ data source) | 🟡 | No in-place update → any change forces recreate-on-update. |
| Linked subscription lookup | `nme_linked_subscription` (data source) | 🟡 | Read-only lookup; subscription linking itself is not managed. |
| Linked resource group create/read/delete | `nme_linked_resource_group` | 🟡 | No in-place update → any change forces recreate-on-update. |
| Linked network create/read/delete | `nme_linked_network` | 🟡 | No in-place update → any change forces recreate-on-update. |
| AD config lookup | `nme_ad_config` (data source) | 🟡 | Read-only lookup; AD config is not managed by the provider. |
| RDP profile / default | `nme_rdp_profile` / `nme_rdp_default_profile` | ✅ | — |
| FSLogix profile / default | `nme_fslogix_profile` / `nme_fslogix_default_profile` | ✅ | — |
| VM deployment profile | `nme_vm_deployment_profile` | ✅ | — |
| Scripted action / group / profile | `nme_scripted_action` / `_group` / `_profile` | ✅ | — |
| User RBAC assignment | `nme_user_assignment` | ✅ | — |

---

## 4. Notes

- **Recreate-on-update resources.** `nme_workspace`, `nme_linked_resource_group`, and
  `nme_linked_network` have no update operation in the NME API. Any change to a managed attribute
  therefore forces Terraform to destroy and recreate the resource. This is expected behavior until
  update methods become available.
- **No host pool data sources.** Host pools can only be read through their managing resource; there
  is no `data.nme_static_host_pool` / `data.nme_dynamic_host_pool` for referencing existing pools.
- **Preliminary config subsets.** `tags`, `backup`, `console_connect`, and `active_directory` are
  exposed as host pool sub-objects but do not yet cover the full breadth of the corresponding UI
  tabs. They are preliminary and subject to change.
- **Imperative actions are out of scope for a Terraform provider.** Operations such as *convert
  pooled ↔ personal*, *clone host pool config*, session host power/reimage/run-script, lock/unlock,
  activate/deactivate, disconnect/logoff, send-message, and force-start auto-scale are one-off
  imperative actions. A declarative provider manages desired end-state only, so these are expected
  to remain in the UI / API rather than the Terraform provider.
- **No provider surface (declarative candidates).** Monitoring/analytics, user self-service, app
  policies, capacity extender, ControlUp, app management (remote apps / app attach), assignments,
  schedules, and auto-scale override profiles are declarative in nature but currently have no
  provider resource.
