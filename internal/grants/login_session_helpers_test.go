package grants_test

import "strconv"

func grantFileJSON(version int, sourceBody string) string {
	return "{\n  \"version\": " + strconv.Itoa(version) + ",\n  \"grants\": [{\n" +
		"    \"profile\": \"admin\",\n    \"expires\": \"" + loginGrantExpiry + "\",\n" +
		"    \"source\": {\n" + sourceBody + "\n    }\n  }]\n}\n"
}

func v1SourceFields(extra string) string {
	body := `        "account_id": "",
        "role_arn": "",
        "sso_account_id": "",
        "sso_role_name": "",
        "credential_process": false`

	if extra == "" {
		return body
	}

	return body + ",\n        " + extra
}

func v2SourceFields(extra string) string {
	body := v1SourceFields("") + `,
        "source_profile": "",
        "credential_source": "",
        "sso_session": "",
        "sso_start_url": "",
        "sso_region": "",
        "external_id": "",
        "chain": []`

	if extra == "" {
		return body
	}

	return body + ",\n        " + extra
}

func plainRoleV2GrantJSON() string {
	source := `        "account_id": "123456789012",
        "role_arn": "` + fixtureRoleARN + `",
        "sso_account_id": "",
        "sso_role_name": "",
        "credential_process": false,
        "source_profile": "",
        "credential_source": "",
        "sso_session": "",
        "sso_start_url": "",
        "sso_region": "",
        "external_id": "",
        "chain": []`

	return grantFileJSON(2, source)
}

func sourceWithHop(sourceLogin, hopLogin bool) string {
	body := `        "account_id": "",
        "role_arn": "",
        "sso_account_id": "",
        "sso_role_name": "",
        "credential_process": false,
        "source_profile": "signin",
        "credential_source": "",
        "sso_session": "",
        "sso_start_url": "",
        "sso_region": "",
        "external_id": ""`

	if sourceLogin {
		body += ",\n        \"login_session\": \"\""
	}

	return body + ",\n        \"chain\": " + hopList(hopLogin)
}

func hopList(includeLogin bool) string {
	body := `[{
          "profile": "signin",
          "account_id": "",
          "role_arn": "",
          "sso_account_id": "",
          "sso_role_name": "",
          "credential_process": false,
          "source_profile": "",
          "credential_source": "",
          "sso_session": "",
          "sso_start_url": "",
          "sso_region": "",
          "external_id": ""`

	if includeLogin {
		body += ",\n          \"login_session\": \"\""
	}

	return body + "\n        }]"
}
