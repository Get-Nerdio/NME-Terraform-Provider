resource "nme_rdp_profile" "example" {
  name     = "example-rdp-profile"
  settings = "drivestoredirect:s:*;audiomode:i:0;videoplaybackmode:i:1;redirectclipboard:i:1;redirectprinters:i:1;devicestoredirect:s:*;redirectcomports:i:1;redirectsmartcards:i:1;usbdevicestoredirect:s:*;enablecredsspsupport:i:1;use multimon:i:1"
}

resource "nme_rdp_default_profile" "example" {
  profile_id = nme_rdp_profile.example.id
}
