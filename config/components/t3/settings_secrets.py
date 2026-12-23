#!/usr/bin/env python3
"""Which t3 settings values hold a credential.

settings-converge.py has to answer two questions about a value: does
this value hold a credential, and does a whole settings FILE hold one?
Both answers come from the same rule, so both live here, next to the
script, instead of in it.

The rule is by field NAME, matched case-insensitively, and recursive: a
value under a secret-named field carries a credential whatever its type
(a string that is a token, or an object that carries one), and a
credential nested deeper than one table is still a credential.

Usage: imported by settings-converge.py, not run.
"""

# The field names that carry a credential.
#
# A value under one of these names is secret whatever its type: a
# string that is a token, or an object that carries one. The names are
# matched case-insensitively because a fleet can spell them any way and
# a credential is a credential whatever it is called.
#
# This list is what lets the converge refuse to take over a key whose
# operator value holds a secret. It is also what makes the refusal
# independent of the shape of the value: a credential nested deeper
# than one table is still found, because the search is recursive.
SECRET_FIELD_NAMES = {
    "apikey",
    "api_key",
    "token",
    "authtoken",
    "auth_token",
    "accesstoken",
    "access_token",
    "password",
    "secret",
    "clientsecret",
    "client_secret",
    "privatekey",
    "private_key",
}


def settings_hold_a_secret(settings):
    """True when the settings hold a resolved credential.

    A credential that was resolved from a staged secret is written into
    settings.json as a plain string. Such a file must not be readable
    by everyone on the box, so the file's mode is tightened to 0600.

    The rule is the same one `value_holds_a_secret` uses, so a file and
    a value are judged the same way: a field whose NAME says it is
    secret carries a credential. A declared EMPTY apiKey is the
    keyless-endpoint form and carries none, so it is not counted.
    """
    return value_holds_a_secret(settings)


def value_holds_a_secret(value):
    """True when a settings VALUE holds a resolved credential.

    `settings_hold_a_secret` asks about a whole settings file; this asks
    about one value. The two differ: a file can hold the operator's own
    credential under some other key while the key stratum is converging
    holds nothing sensitive at all.

    The search is RECURSIVE and by field NAME, because the shape of a
    credential is not fixed: `textGenerators` is a table of generator
    tables, but a fleet can declare any owned key, and a credential
    nested one level deeper than the test looks for is still a
    credential. A field name in this set means the value under it is
    secret, whatever the value's type: a string that is a token, or an
    object that carries one.
    """
    if isinstance(value, dict):
        for name, item in value.items():
            if str(name).lower() in SECRET_FIELD_NAMES:
                # A declared EMPTY apiKey is the keyless-endpoint form
                # and carries no credential. An empty string under any
                # other secret-named field is equally nothing.
                if item == "" or item is None:
                    continue
                return True
            if value_holds_a_secret(item):
                return True
        return False
    if isinstance(value, list):
        return any(value_holds_a_secret(item) for item in value)
    return False
