resource "nme_auto_scale_profile" "default_mode" {
  name        = "Default profile example"
  mode        = "Default"
  description = "Profile with default settings."

  default = {
    auto_scale_method = "Dynamic"

    avd_properties = {
      max_sessions_per_host = 10
      load_balancing        = "BreadthFirst"
      start_vm_on_connect   = false
    }

    size = {
      active_host_type       = "Running"
      host_pool_capacity     = 10
      min_active_hosts_count = 10
      burst_capacity         = 10
    }

    triggers = [
      {
        trigger_type = "CPUUsage"
        cpu = {
          scale_out = {
            average_time_range_in_minutes = 5
            host_change_count             = 1
            value                         = 65
          }
          scale_in = {
            average_time_range_in_minutes = 15
            host_change_count             = 1
            value                         = 40
          }
        }
      }
    ]

    scale_in_policy = {
      restriction = {
        enable            = false
        put_to_drain_mode = false
      }
      aggressiveness = "Low"
      messaging = {
        minutes_before_remove = 10
        message               = "Sorry for the interruption. We are doing some maintenance and need you to log out. We will be terminating your session in 10 minutes if you haven't logged out by then."
      }
    }

    rolling_drain_mode = {
      is_enabled = true
      windows = [
        {
          name                    = "Window 1"
          start_time              = "12:00:00"
          percent                 = 50
          load_balancing          = "DepthFirst"
          scale_in_aggressiveness = "High"
        }
      ]
    }

    pre_stage = {
      enable = true
      config = {
        days = [1]
        start_work = {
          duration = 600
          hour     = 8
          minutes  = 0
        }
        hosts_to_be_ready_measure_type = "Count"
        hosts_to_be_ready              = 10
        pre_stage_disk_type            = true
        pre_stage_unassigned           = false
        pre_stage_unassigned_hosts     = false
      }
      is_multiple_configs_mode = false
    }

    auto_heal = {
      enable = true
      configs = [
        {
          wvd_statuses                     = ["FSLogixNotHealthy"]
          session_criteria                 = "WithoutSessions"
          stale_heartbeat_minutes          = 30
          wait_minutes_before_first_action = 5
          wait_minutes                     = 5
          actions = [
            {
              type = "RestartVm"
            },
            {
              type               = "ScriptedAction"
              scripted_action_id = 1
            },
            {
              type = "RestartVm"
            }
          ]
        }
      ]
    }
  }
}

resource "nme_auto_scale_profile" "working_hours_mode" {
  name        = "Schedule-based profile example"
  mode        = "WorkingHours"
  description = "Profile with schedule-based settings."

  working_hours = {
    avd_properties = {
      start_vm_on_connect = false
    }

    triggers = [
      {
        trigger_type = "PersonalAutoGrow"
        personal_auto_grow = {
          unit                 = 1
          unassigned_threshold = 3
        }
      },
      {
        trigger_type = "PersonalAutoShrink"
        personal_auto_shrink = {
          session_type                        = "All"
          action                              = "DeleteVm"
          host_idle_days_threshold            = 30
          deletion_delay                      = 1
          excluded_objects                    = []
          is_notifications_enabled            = false
          exclude_unassigned                  = false
          admin_notification_emails           = []
          notification_subject_template       = "WARNING: Your personal AVD desktop will be deleted"
          notification_template               = "<p>This is an automated notification.</p><p>Your personal Azure Virtual Desktop (%HOSTNAME%) on hostpool %HOSTPOOL% has not been accessed for %HOST_IDLE_DAYS% days (the threshold is %HOST_IDLE_DAYS_THRESHOLD% days). This desktop is now scheduled for deletion at %SHRINK_TIME_UTC% on %SHRINK_DATE%.Once deleted, you will no longer be able to access it and any data stored on this desktop will be irretrievably lost.</p><p>To prevent this deletion, please log into your desktop as soon as possible and stay connected for at least 30 minutes.</p>"
          notification_frequency              = 1
          admin_notification_template         = "<p>This is an automated notification.</p><p>The personal Azure Virtual Desktop (%HOSTNAME%) for user %USER_NAME% has not been accessed for %HOST_IDLE_DAYS% days (the threshold is %HOST_IDLE_DAYS_THRESHOLD% days). This desktop is now scheduled for deletion at %SHRINK_TIME_UTC% on %SHRINK_DATE%.</p><p>To prevent this deletion, please exclude the host from auto-scale using the host's context menu.</p>"
          admin_notification_subject_template = "WARNING: Personal AVD desktop will be deleted on %SHRINK_DATE%"
        }
      }
    ]

    scale_in_policy = {
      aggressiveness = "Low"
      messaging = {
        minutes_before_remove = 10
        message               = "Sorry for the interruption. We are doing some maintenance and need you to log out. We will be terminating your session in 10 minutes if you haven't logged out by then."
      }
    }

    auto_heal = {
      enable = true
      configs = [
        {
          wvd_statuses                     = ["FSLogixNotHealthy"]
          session_criteria                 = "WithoutSessions"
          stale_heartbeat_minutes          = 30
          wait_minutes_before_first_action = 5
          wait_minutes                     = 5
          actions = [
            {
              type = "RestartVm"
            },
            {
              type               = "ScriptedAction"
              scripted_action_id = 1
            },
            {
              type = "RestartVm"
            }
          ]
        }
      ]
    }

    working_hours = {
      days = [1]
      time_interval = {
        duration = 600
        hour     = 8
        minutes  = 0
      }
    }

    os_disk_pre_stage = {
      mode   = "Default"
      target = "All"
    }

    power_timing = {
      power_on_timing  = "Continuously"
      power_off_timing = "Continuously"
      target_hosts     = "All"
    }
  }
}

resource "nme_auto_scale_profile" "user_driven_mode" {
  name        = "User-driven profile example"
  mode        = "UserDriven"
  description = "Profile with user-driven settings."

  user_driven = {
    pre_stage_hosts = {
      enable = true
      configs = [
        {
          days             = [1]
          start_work       = "08:00:00"
          duration_minutes = 60
        }
      ]
      pre_stage_if_unassigned = false
    }

    avd_properties = {
      start_vm_on_connect = false
    }

    triggers = [
      {
        trigger_type = "UserDriven"
        user_driven = {
          stop_delay_minutes     = 10
          min_available_sessions = 0
          bypass_drain_mode      = false
        }
      },
      {
        trigger_type = "PersonalAutoGrow"
        personal_auto_grow = {
          unit                 = 1
          unassigned_threshold = 3
        }
      },
      {
        trigger_type = "PersonalAutoShrink"
        personal_auto_shrink = {
          session_type                        = "All"
          action                              = "DeleteVm"
          host_idle_days_threshold            = 30
          deletion_delay                      = 1
          excluded_objects                    = []
          is_notifications_enabled            = false
          exclude_unassigned                  = false
          admin_notification_emails           = []
          notification_subject_template       = "WARNING: Your personal AVD desktop will be deleted"
          notification_template               = "<p>This is an automated notification.</p><p>Your personal Azure Virtual Desktop (%HOSTNAME%) on hostpool %HOSTPOOL% has not been accessed for %HOST_IDLE_DAYS% days (the threshold is %HOST_IDLE_DAYS_THRESHOLD% days). This desktop is now scheduled for deletion at %SHRINK_TIME_UTC% on %SHRINK_DATE%.Once deleted, you will no longer be able to access it and any data stored on this desktop will be irretrievably lost.</p><p>To prevent this deletion, please log into your desktop as soon as possible and stay connected for at least 30 minutes.</p>"
          notification_frequency              = 1
          admin_notification_template         = "<p>This is an automated notification.</p><p>The personal Azure Virtual Desktop (%HOSTNAME%) for user %USER_NAME% has not been accessed for %HOST_IDLE_DAYS% days (the threshold is %HOST_IDLE_DAYS_THRESHOLD% days). This desktop is now scheduled for deletion at %SHRINK_TIME_UTC% on %SHRINK_DATE%.</p><p>To prevent this deletion, please exclude the host from auto-scale using the host's context menu.</p>"
          admin_notification_subject_template = "WARNING: Personal AVD desktop will be deleted on %SHRINK_DATE%"
        }
      }
    ]

    auto_heal = {
      enable = true
      configs = [
        {
          wvd_statuses                     = ["FSLogixNotHealthy"]
          session_criteria                 = "WithoutSessions"
          stale_heartbeat_minutes          = 30
          wait_minutes_before_first_action = 5
          wait_minutes                     = 5
          actions = [
            {
              type = "RestartVm"
            },
            {
              type               = "ScriptedAction"
              scripted_action_id = 1
            },
            {
              type = "RestartVm"
            }
          ]
        }
      ]
    }

    working_hours = {
      days = [1]
      time_interval = {
        duration = 600
        hour     = 8
        minutes  = 0
      }
    }

    os_disk_pre_stage = {
      mode   = "Default"
      target = "Assigned"
    }
  }
}
