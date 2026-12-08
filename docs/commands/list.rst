************
cobbler list
************

This list all the names grouped by type. Identically to ``cobbler report`` there are subcommands for most of the other
Cobbler commands. (Currently: distro, profile, system, interface, repo, image, menu, template, distro-group,
profile-group, system-group)

.. code-block:: shell

    $ cobbler list

Output format
=============

By default the names are printed as plain text. The ``--format`` flag of ``cobbler list`` and of every ``list``
subcommand selects a machine-readable output instead, which is useful in scripts. Valid values are ``plain`` (default),
``json`` and ``yaml``.

The global ``cobbler list`` prints an object with one key per type. The ``list`` subcommands of the item types print
the sorted names as an array. ``cobbler interface list`` groups the interface names by the name of their system, like
the plain output does.

.. code-block:: shell

    $ cobbler distro list --format json
    [
      "centos-9",
      "ubuntu-24.04"
    ]

    $ cobbler interface list --format yaml
    system-a:
        - eth0
        - eth1
    system-b:
        - eth0

    $ cobbler list --format json | jq '.distros'
