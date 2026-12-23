# Bitbucket Command Line Interface

[bb](https://github.com/gildas/bitbucket-cli) is the missing command line interface for Bitbucket. It brings the power of the Bitbucket platform to your command line. Creating and merging Pull Requests, cloning repositories, and more are now just a few keystrokes away.

## Installation

### Linux

You can grab the latest binary package on the [Downloads](https://github.com/gildas/bitbucket-cli/releases) pages.

On Debian/Ubuntu distributions, you can use my package repository. First download the signing key:

```bash
curl -fsSL https://gildas.github.io/apt/gildas-archive-keyring.gpg | \
  sudo tee /usr/share/keyrings/gildas-archive-keyring.gpg >/dev/null
```

Add this source:

```bash
echo "deb [arch=amd64,arm64 signed-by=/usr/share/keyrings/gildas-archive-keyring.gpg] https://gildas.github.io/apt stable main" | sudo tee /etc/apt/sources.list.d/gildas.list
sudo apt update
```

Then install `bb` with:

```bash
sudo apt install bitbucket-cli
```

If you use [Homebrew](https://brew.sh), you can install `bb` with:

```bash
brew install gildas/tap/bitbucket-cli
```

You can also install `bb` with snap:

```bash
sudo snap install bitbucket-cli
sudo snap alias bitbucket-cli bb
```

[![Get it from the Snap Store](https://snapcraft.io/static/images/badges/en/snap-store-black.svg)](https://snapcraft.io/bitbucket-cli)

After it is installed, you need to connect `bb` to the Password Manager Service (Secret Service) to store your credentials:

```bash
sudo snap connect bitbucket-cli:password-manager-service
```

### macOS

You can get `bb` from [Homebrew](https://brew.sh) with:

```bash
brew install gildas/tap/bitbucket-cli
```

### Windows

You can get `bb` from [Chocolatey](https://chocolatey.org) with:

```bash
choco install bitbucket-cli
```

You can also install `bb` with [scoop](https://scoop.sh):

```bash
scoop bucket add gildas https://github.com/gildas/scoop-bucket
scoop install bitbucket-cli
```

### Go

If you have Go installed, you can install `bb` with:

```bash
go install github.com/gildas/bitbucket-cli@latest
mv $GOPATH/bin/bitbucket-cli $GOPATH/bin/bb
```

This method also allows you to install `bb` from the development (`dev`) branch with:

```bash
go install github.com/gildas/bitbucket-cli@dev
mv $GOPATH/bin/bitbucket-cli $GOPATH/bin/bb
```

### Binaries

You can download the latest version of `bb` from the [downloads](https://github.com/gildas/bitbucket-cli/releases) page.

Once you get the `bb` executable, you can install/copy it anywhere in your `$PATH`.

## Usage

`bb` is a modern command line interface. It uses subcommands to perform actions. You can get help on any subcommand by running `bb <subcommand> --help`.

General help is also available by running `bb --help` or `bb help`.

By default `bb` works in the current git repository. You can specify a Bitbucket repository with the `--repository` flag.

`bb` recognizes git remotes pointing to `bitbucket.org` as well as to `ssh.bitbucket.org`, the new hostname Bitbucket Cloud uses for git over SSH starting November 12, 2026 (for example, `git@ssh.bitbucket.org:myworkspace/myrepository.git` or `ssh://git@ssh.bitbucket.org/myworkspace/myrepository.git`).

Many commands and flags are dynamically auto-completed. See the [Completion](#completion) section for more information about completion.

Most `delete`, `upload`, and `download` commands support multiple arguments. You can pass a list of arguments:

```bash
bb repo delete myrepository1 myrepository2 myrepository3
```

You can also read the arguments from a file with `@path`, one argument per line (empty lines and lines starting with `#` are skipped), or from the standard input with `@-`. They can be mixed with regular arguments:

```bash
cat repositories.txt
# repositories to clean up
myrepository1
myrepository2

bb repo delete @repositories.txt
bb repo delete @repositories.txt myrepository3
bb repo list --columns slug --output tsv | tail -n +2 | grep old- | bb repo delete @- --dry-run
```

If an argument really starts with `@`, write `@@` instead (`@@release.zip` stands for `@release.zip`). An empty file is an error, so a command never silently does nothing. Paths can start with `~/` (`@~/lists/repositories.txt`), even though shells do not expand `~` after `@`.

File names are auto-completed after the `@`: `bb repo delete @rep<TAB>` completes to `bb repo delete @repositories.txt`.

**Note:** In PowerShell, `@` is the splatting operator, so `@repositories.txt` must be escaped with a backtick (`` `@repositories.txt ``) or quoted (`'@repositories.txt'`). The completion works with the backtick form.

The completion of these commands keeps proposing values for each new argument, and leaves out the ones already given.

You can tell `bb` to stop on the first error, warn on errors, or ignore errors when processing multiple arguments with the `--stop-on-error`, `--warn-on-error`, or `--ignore-errors` flags.

All commands that would modify something on Bitbucket now allow you to preview the changes before applying them. You can use the `--dry-run` flag (also known as `--noop` or `--whatif`) to see what would happen.

```bash
bb repo delete myrepository3 --dry-run
```

Most commands will support the `--workspace` and `--repository` flags to specify the workspace and repository to use. If not provided, the workspace and repository will be determined from the git configuration or the profile configuration (in that order). The workspace and repository can be combined in the `--repository` flag in the form `workspace/repository`. For example:

```bash
bb repo list --workspace myworkspace
bb pullrequest list --repository myrepository
bb pullrequest list --workspace myworkspace --repository myrepository
bb pullrequest list --repository myworkspace/myrepository
```

The `--workspace` flag is also dynamically auto-completed with the workspaces you have access to. Its value is not case sensitive, `--workspace myworkspace` and `--workspace MyWorkspace` designate the same workspace.

When reading the git configuration, `bb` uses the `origin` remote, or the first remote pointing to Bitbucket if there is no `origin`. If your repository has several Bitbucket remotes, you can choose the one to use with the `--git-remote` flag:

```bash
git remote -v
# origin   git@ssh.bitbucket.org:myworkspace/myrepository.git (fetch)
# upstream git@ssh.bitbucket.org:otherworkspace/otherrepository.git (fetch)

bb pullrequest list                       # uses myworkspace/myrepository
bb pullrequest list --git-remote upstream # uses otherworkspace/otherrepository
```

The `--git-remote` flag gives both the workspace and the repository, but `--workspace` and `--repository` take precedence over it. If the remote does not exist or does not point to Bitbucket, `bb` reports an error instead of falling back to the profile configuration. The `--git-remote` flag is dynamically auto-completed with the Bitbucket remotes of the current git repository.

`get` and `list` commands support the `--columns` flag to specify which columns to display in the output. You can pass a comma-separated list of columns, repeat the flag, or use `all` to display all columns. If you do not provide this flag, the default columns are displayed.

```bash
bb repo list --columns all
bb repo list --columns name,slug,project
bb repo list --columns name --columns slug
```

`list` commands also support the `--sort` flag to sort the output by a specific column. You can pass a comma-separated list of columns, repeat the flag, or use `all` to sort by all columns. If you do not provide this flag, the default sorting is used.

```bash
bb repo list --sort name
```

`list` commands also support the `--query` flag to filter the output by a specific query. The query syntax is similar to the one used in the Bitbucket web interface. For example, to filter Pull Requests updated after a specific date:

```bash
bb pullrequest list --query 'updated_on > 2025-12-31'
```

Please refer to the [Bitbucket API documentation](https://developer.atlassian.com/cloud/bitbucket/rest/intro/#filtering) for more information about the supported query syntax and fields.

`list` commands also support the `--page-length` flag to set the number of items to retrieve per request to Bitbucket API at a time. By default, the page length is set on the profile (with `--default-page-length`) and the default is 50. You can set it to a value between 1 and 100.

```bash
bb repo list --page-length 25
```

You can get more information about what `bb` is doing with the `--verbose` flag, and you can display the version of `bb` with the `--version` flag.

### Output

`bb` outputs a table by default. You can change the output format with the `--output` flag,  by setting the `BB_OUTPUT_FORMAT` environment variable, or by modifying the profile configuration (See [Profiles](#profiles)).

The following formats are supported:

- `csv`: CSV
- `json`: JSON
- `yaml`: YAML
- `tsv`: TSV
- `table`: Table
- `value`: displays the value(s) of the selected column(s) separated by a space

For example:

```bash
bb --output json workspace list
```

Or

```bash
bb workspace list --output json
```

Changing the format with the environment variable `BB_OUTPUT_FORMAT` can be done like this:

```bash
export BB_OUTPUT_FORMAT=json
bb workspace list
```

The Table output format displays the data in a human-readable format. Here is an example of the output for the `bb pullrequest list` command:

```bash
$ bb pr list --state all
+----+---------------------------+--------------------------------+---------------------+-------------+----------+
| ID |           TITLE           |          DESCRIPTION           |       SOURCE        | DESTINATION |  STATE   |
+----+---------------------------+--------------------------------+---------------------+-------------+----------+
|  1 | Merge feature/links       | Feature links. Do not delete   | feature/links       | dev         | DECLINED |
|    |                           | the feature branch after the   |                     |             |          |
|    |                           | merge.                         |                     |             |          |
|  2 | Merge feature/links       | Feature links. Do not delete   | feature/links       | dev         | MERGED   |
|    |                           | the feature branch after the   |                     |             |          |
|    |                           | merge.                         |                     |             |          |
|  3 | Merge release/1.0.0       | Feature 1.0.0. Do not delete   | release/1.0.0       | master      | MERGED   |
|    |                           | the feature branch after the   |                     |             |          |
|    |                           | merge.                         |                     |             |          |
|  4 | Merge feature/bb          | Feature bb. Do not delete the  | feature/bb          | dev         | DECLINED |
|    |                           | feature branch after the merge |                     |             |          |
|  5 | Merge feature/bb          | Feature bb. Do not delete the  | feature/bb          | dev         | MERGED   |
|    |                           | feature branch after the merge |                     |             |          |
|  6 | Merge feature/bb-doc      | Feature bb-doc. Do not delete  | feature/bb-doc      | dev         | MERGED   |
|    |                           | the feature branch after the   |                     |             |          |
|    |                           | merge.                         |                     |             |          |
+----+---------------------------+--------------------------------+---------------------+-------------+----------+
```

### Profiles

#### Setting up OAUTH 2.0

To add an OAuth 2.0 profile, you need to create an OAuth consumer on Bitbucket. First, go to the settings page <https://bitbucket.org/xxxx/workspace/settings> of the Bitbucket workspace you want a consumer for (where `xxxx` is the workspace name/ID). On that page, click on the `OAuth clients` link in the `Apps and features` section. Then click on the `Create OAuth client` button. Fill in the form.

![OAuth clients](images/bitbucket-add-oauth.png)

To use an [OAuth 2.0 with Authorization Code Grant](https://developer.atlassian.com/cloud/bitbucket/rest/intro/#1--authorization-code-grant--4-1-), you will need to fill in the `Callback URL` with a link like <http://localhost:yyyy> (where `yyyy` is the port you want to use and provide to the `--callback-port` flag of `bb profile create`) and **do not** enable the check box for `This is a private consumer`.

To use an [OAuth 2.0 with Client Credentials](https://developer.atlassian.com/cloud/bitbucket/rest/intro/#3--client-credentials-grant--4-4-), you will need to enable the check box for `This is a private consumer` and add a _dummy_ `Callback URL`.

In both cases, you will need to fill in the permissions you want to grant to the consumer.

Once you hit the `Save` button, your OAuth consumer will be created and you can use the credentials (client identifier and secret) provided to configure your profile with `bb`.

#### Managing Profiles

`bb` uses profiles to store your Bitbucket credentials. You can create a profile with the `bb profile create` command:

```bash
bb profile create \
  --name              myprofile \
  --default-workspace myworkspace \
  --client-id         <your-client-id> \
  --client-secret     <your-client-secret> \
  --callback-port     8080
```

You should define the default workspace for the profile with the `--default-workspace` flag. This will allow you to use `bb` without specifying the workspace every time.

You can also pass the `--default` flag to make this profile the default one, or pass a `--output` flag to change the profile output format. If you use only one profile, it will be used as the default profile.

You can also pass the `--default-project` flag to set the default project for this profile.

You can also pass the `--default-ssh-key-file` flag to set the default SSH key file to use when cloning repositories with the `ssh` protocol.

You can also pass the `--progress` flag to display a progress bar when upload/downloading artifacts and attachments.

You can also pass the `--default-page-length` flag to set the number of items retrieved per request by `list` commands (between 1 and 100, default is 50).

You can also pass the `--error-processing` flag to set how errors are handled when processing multiple arguments. The supported values are `StopOnError` (default), `WarnOnError`, and `IgnoreErrors`. This can be overridden with the `--stop-on-error`, `--warn-on-error`, or `--ignore-errors` flags.

You can also pass the `--description` flag to add a description to the profile.

By default, the password or client secret is stored in the vault of the operating system (Windows Credential Manager, macOS Keychain, or Linux Secret Service). You can pass the `--no-vault` flag to disable this feature and store the password or client secret in plain text in the configuration file. This is not recommended, but can be useful for testing purposes.

If the vault is not available, `bb` fails and stores nothing: it never falls back to plain text on its own. Without a vault, you can keep the password or API token in a private file and pass its path with the `--password-file` flag:

```bash
bb profile create --name myprofile --user <your-email> --password-file ~/.secrets/bitbucket-token
```

The configuration contains only the path, `bb` reads the file each time it needs it. The file must be a regular file (not a symbolic link), belong to you, and be inaccessible to other users (`chmod 600`). This also keeps the token out of your shell history and of the process list. Password files are not supported on Windows.

Once the profile is created in `bb`, for an [OAuth 2.0 with Authorization Code Grant](https://developer.atlassian.com/cloud/bitbucket/rest/intro/#1--authorization-code-grant--4-1-), you will need to authorize the profile with the following command:

```bash
bb profile authorize myprofile
```

You can also use the `--verbose` to get some information about the authorization process.

Profiles support the following authentications:

- [OAuth 2.0 with Authorization Code Grant](https://developer.atlassian.com/cloud/bitbucket/rest/intro/#1--authorization-code-grant--4-1-) with the `--client-id`, `--client-secret`, and `--callback-port` flags. See the [Setting Up an OAUTH 2.0 Profile](#setting-up-oauth-20) section for more information about how to create an OAuth client and authorize the profile.
- [OAuth 2.0 with Client Credentials](https://developer.atlassian.com/cloud/bitbucket/rest/intro/#3--client-credentials-grant--4-4-) with the `--client-id` and `--client-secret` flags. See the [Setting Up an OAUTH 2.0 Profile](#setting-up-oauth-20) section for more information about how to create an OAuth client.
- [API tokens](https://support.atlassian.com/bitbucket-cloud/docs/api-tokens/) with the `--user` and `--password-file` (or `--password`) flags. The user is the **Atlassian account email** and the password is the API token in this case.
- ~~[App passwords](https://support.atlassian.com/bitbucket-cloud/docs/app-passwords/) with the `--user` and `--password` flags.~~ [App passwords are deprecated by Atlassian in favour of API tokens as of June 9, 2025 and will stop working entirely on June 9, 2026](https://www.atlassian.com/blog/bitbucket/bitbucket-cloud-transitions-to-api-tokens-enhancing-security-with-app-password-deprecation). Use API tokens instead.
- [Repository Access Tokens](https://support.atlassian.com/bitbucket-cloud/docs/repository-access-tokens/), [Project Access Tokens](https://support.atlassian.com/bitbucket-cloud/docs/project-access-tokens/), [Workspace Access Tokens](https://support.atlassian.com/bitbucket-cloud/docs/workspace-access-tokens/) with the `--access-token` flags. Using Project/Workspace Access Tokens requires a Premium plan on Bitbucket Cloud. Using Repository Access Tokens does not require a Premium plan, but the token will only have access to the repository it was created for.

Permission Scopes:

- [OAuth 2.0 scopes](https://developer.atlassian.com/cloud/bitbucket/rest/intro/#bitbucket-oauth-2-0-scopes)
- [API token permissions](https://support.atlassian.com/bitbucket-cloud/docs/api-token-permissions/)

When you use a user/password, the password is stored in the vault of the operating system (Windows Credential Manager, macOS Keychain, or Linux Secret Service). You can pass the `--no-vault` flag to disable this feature and store the password in plain text in the configuration file. This is not recommended, but can be useful for testing purposes. On Linux and macOS, you can also pass the `--vault-key` flag to set the key to use in the system keychain. By default, the key is `bitbucket-cli`. On Windows, this option is not available.

You can also pass the `--clone-protocol` flag to set the default protocol to use when cloning repositories. The supported protocols are `https`, `git`, and `ssh`. This option can be overridden with the `--protocol` flag when using `repo clone`.

In case you are not using a user/password, you can also pass a `--clone-user` flag to set the username to use when cloning repositories with the `https` protocol. If you use a user/password, you don't need to set this flag, usually, as the username will be used for cloning repositories. This option can be overridden with the `--user` flag when using `repo clone`.

You can get the list of your profiles with the `bb profile list` command:

```bash
bb profile list
```

You can get the details of a profile with the `bb profile get` or `bb profile show` command:

```bash
bb profile get myprofile
```

By default, the profile details will not show the password client secret, or access token. You can use the `--show-secrets` flag to display them:

```bash
bb profile get myprofile --show-secrets
bb profile list --show-secrets
```

You can get the details of the current profile:

```bash
bb profile get --current
```

Or:

```bash
bb profile which
```

The `which` command also accepts `--columns` to select which profile fields to display. For example, to display only the current profile's name:

```bash
bb profile which --columns name
```

You can combine the `--columns` and `--output` flags to display the current profile's name:

```bash
bb profile which --columns name --output value
```

You can update a profile with the `bb profile update` command:

```bash
bb profile update myprofile \
  --client-id <your-client-id> \
  --client-secret <your-client-secret>
```

If the profile was not using the vault to store the credentials and you update it with new credentials, the updated profile will keep using plain text to store the credentials. If the profile was using the vault and you update it with new credentials, the updated profile will keep using the vault to store the credentials.

You can move the profile credentials to the vault with the `bb profile update`:

```bash
bb profile update myprofile --to-vault
```

During that process, you cannot change the credentials. But you can specify the vault key for non Windows OS with the `--vault-key` flag:

```bash
bb profile update myprofile --to-vault --vault-key my-vault-key
```

The default vault key is `bitbucket-cli`.

You can delete a profile with the `bb profile delete` command:

```bash
bb profile delete myprofile
```

You can delete all profiles with the `--all` flag:

```bash
bb profile delete --all
```

You can set the default profile with the `bb profile use` command:

```bash
bb profile use myprofile
```

You can also set the profile with the environment variable `BB_PROFILE`:

```bash
export BB_PROFILE=myprofile
```

The profile can also come from your current `.git/config` file. You can set the `bb.profile` variable in the `[bitbucket "cli"]` section of your `.git/config` file:

```ini
[bitbucket "cli"]
  profile = myprofile
```

```bash
git config --local bitbucket.cli.profile myprofile
```

The current profile comes in order from:

- the `--profile` flag
- the `BB_PROFILE` environment variable
- the `profile` variable in the `[bitbucket "cli"]` section of your `.git/config` file,  
  if the profile does not exist, the command will print a warning and use the default profile
- the profile marked `default` in the configuration file
- the first profile in the configuration file

Profiles are stored in the configuration file (YAML format). By default, the configuration file is located:

- on Linux: `$XDG_CONFIG_HOME/bitbucket/config-cli.yml`, or `~/.config/bitbucket/config-cli.yml`
- on macOS: `$HOME/Library/Application Support/bitbucket/config-cli.yml`
- on Windows: `%AppData%\bitbucket\config-cli.yml`
- on Plan 9: `$home/lib/bitbucket/config-cli.yml`

If the user configuration folder cannot be determined, `~/.bitbucket-cli` is used instead.

You can also override the location of the configuration file with the environment variable `BB_CONFIG` or the `--config` flag:

```bash
export BB_CONFIG=~/.bb/config.json
```

```bash
bb --config ~/.bb/config.json workspace list
```

### Users

You can get the details of your user with the `bb user me` command:

```bash
bb user me
```

You can get the email addresses of your user with the `--emails` flag:

```bash
bb user me --emails
```

You can get the details of a user with the `bb user get` or `bb user show` command:

```bash
bb user get {UUID}
```

Or,

```bash
bb user get UUID
```

### Workspaces

You can list workspaces with the `bb workspace list` command:

```bash
bb workspace list
```

You can get the current workspace with the `bb workspace current` command:

```bash
bb workspace current
```

You can also get the details of a workspace with the `bb workspace get` or `bb workspace show` command:

```bash
bb workspace get myworkspace
```

Additionally, you can get the members of a workspace with the flag `--members`:

```bash
bb workspace get myworkspace --members
```

Or, even, a specific member with the flag `--member`:

```bash
bb workspace get myworkspace --member mymember
```

You can get your permission in a workspace with the `bb workspace permission get` command:

```bash
bb workspace permission get myworkspace
```

You can list all user permissions in a workspace with the `bb workspace permission list` command:

```bash
bb workspace permission list myworkspace
```

### Groups

**Note:** Bitbucket Cloud does not provide groups in its 2.0 REST API yet, so these commands use the deprecated, but still supported, [1.0 groups endpoint](https://support.atlassian.com/bitbucket-cloud/docs/groups-endpoint/).

You can list the groups of a workspace with the `bb group list` command:

```bash
bb group list --workspace myworkspace
```

You can also get the details of a group with the `bb group get` or `bb group show` command:

```bash
bb group get developers
```

You can list the members of a group with the `--members` flag:

```bash
bb group get developers --members
```

As getting the groups via the 1.0 API is slow, the groups of a workspace are kept in the cache (see [Cache](#cache)). Use `bb cache clear` to see groups that were created or changed outside of `bb`.

You can create a group with the `bb group create` command:

```bash
bb group create --name "Developers"
```

You can also set the group's permission on the workspace repositories (`read`, `write`, or `admin`) and whether new workspace members are automatically added to the group with the `--permission` and `--auto-add` flags:

```bash
bb group create --name "Developers" --permission write --auto-add
```

You can update a group with the `bb group update` command:

```bash
bb group update developers --name "Core Developers" --permission admin
```

You can delete one or more groups with the `bb group delete` command:

```bash
bb group delete developers testers
```

Groups are identified by their slug, which Bitbucket builds from the group's name by converting spaces to dashes and lowercasing the text.

#### Group Members

You can list the members of a group with the `bb group member list` command (alias: `ls`):

```bash
bb group member list developers
bb group member list developers --columns name,nickname,account --sort name
```

You can add a workspace member to a group with the `bb group member add` command:

```bash
bb group member add developers jdoe
```

You can remove a member from a group with the `bb group member remove` command (aliases: `delete`, `del`, `rm`):

```bash
bb group member remove developers jdoe
```

The user can be given by their Account ID, UUID, nickname, or display name (quote it if it contains spaces). `bb group member add` only accepts users who are members of the workspace, and does nothing if the user is already in the group.

The group slug and the user are dynamically auto-completed: `bb group member add` proposes the workspace members who are not in the group yet, and `bb group member remove` proposes the members of the group. Users are completed by their nickname, without regard to case (see [Completion](#completion) for the shell settings this needs).

Adding or removing a member refreshes the groups kept in the cache, so `bb group get --members` shows the change right away.

### Projects

You can list projects with the `bb project list` command:

```bash
bb project list
```

You can also get the details of a project with the `bb project get` or `bb project show` command:

```bash
bb project get myproject
```

You can create a project with the `bb project create` command:

```bash
bb project create \
  --name myproject \
  --key MYPROJECT
```

You can also set the project's description, visibility, and avatar with the `--description`, `--is-private`, and `--avatar-file` (or `--avatar-url`) flags.

You can update a project with the `bb project update` command:

```bash
bb project update myproject \
  --name myproject
```

You can delete a project with the `bb project delete` command:

```bash
bb project delete myproject
```

#### Project Default Reviewers

You can list the default reviewers of a project with the `bb project reviewer list` command. Similarly to the `--workspace`, if the `--project` flag is not provided, the default project of the workspace is used (if the workspace does not have a default project, the command will fail):

```bash
bb project reviewer list --workspace myworkspace --project myproject
bb project reviewer list --project myproject
bb project reviewer list
```

You can add a default reviewer to a project with the `bb project reviewer add` command:

```bash
bb project reviewer add userUUID
```

The `{}` around the `userUUID` are optional.

You can remove a default reviewer from a project with the `bb project reviewer delete` or `bb project reviewer remove` command:

```bash
bb project reviewer remove userUUID
```

 You can get the details of a default reviewer with the `bb project reviewer get` or `bb project reviewer show` command:

```bash
bb project reviewer get --project myproject userUUID
```

### Repositories

You can list repositories with the `bb repo list` command:

```bash
bb repo list --workspace myworkspace
```

If you do not provide a workspace, the command will attempt to list all repositories you have access to, which can take a very long time.

You can narrow down the list of repositories with the `--role`, `--project`, `--project-key`, `--has-issues`, `--has-wiki`, `--is-private`, `--language`, and `--main-branch` flags:

```bash
bb repo list \
  --workspace myworkspace \
  --role        owner \
  --project     myproject \
  --has-issues  true \
  --has-wiki    true \
  --is-private  false \
  --language    go \
  --main-branch master
```

All filterers are optional and combined with an AND operator.

You can get the current repository with the `bb repo current` command:

```bash
bb repo current
```

You can also get the details of a repository with the `bb repo get` or `bb repo show` command:

```bash
bb repo get myrepository
```

You can clone a repository with the `bb repo clone` command:

```bash
bb repo clone myworkspace/myrepository
```

Or, with the `--workspace` flag:

```bash
bb repo clone --workspace myworkspace myrepository
```

Or, using the profile's default workspace:

```bash
bb repo clone myrepository
```

By default, the repository is cloned in a folder with the same name as the repository. You can specify a different folder with the `--destination` flag:

```bash
bb repo clone --workspace myworkspace --destination myfolder myrepository
```

You can clone a bare repository with the `--bare` flag.

The repository uses the active profile's clone protocol when one is configured and otherwise falls back to `git`. You can override it for this clone with the `--protocol` flag. The supported protocols are `https`, `git`, and `ssh`. The profile default can be set with the `--clone-protocol` flag when creating or updating a profile.

The `git` and `ssh` protocols clone from `ssh.bitbucket.org` (`git@ssh.bitbucket.org:myworkspace/myrepository.git` and `ssh://git@ssh.bitbucket.org/myworkspace/myrepository.git`), while the `https` protocol clones from `https://bitbucket.org/myworkspace/myrepository.git`. With the `git` protocol, authentication is done by your SSH agent.

**Note**: With the `git` and `ssh` protocols, the host key of `ssh.bitbucket.org` is verified against your `~/.ssh/known_hosts` file. If that file only knows about `bitbucket.org`, the clone may fail with a host key error. Connect once to the new hostname with `ssh` to add it, after checking the fingerprint against the ones published in the Bitbucket Cloud documentation:

```bash
ssh -T git@ssh.bitbucket.org
```

```bash
bb repo clone --protocol https myrepository
```

When using the `ssh` protocol, you can also specify the SSH key to use with the `--ssh-key-file` flag. If not provided, the key set in the profile (`--default-ssh-key-file`) is used, and if nothing is configured: `~/.ssh/id_rsa`:

```bash
bb repo clone --protocol ssh --ssh-key-file /path/to/ssh/key myrepository
```

When using the `https` protocol while cloning a private repository, you can specify the username to use for authentication with the `--user` flag. If the username is not provided, the `cloneUser` from the profile is used. If the profile does not have a `cloneUser`, you cannot clone a private repository with the `https` protocol.

```bash
bb repo clone --protocol https --user myusername myrepository
```

 For authenticated HTTPS clones, `bb` invokes your system `git` with the username from `--user`, the profile's `cloneUser`, or the profile's `user`, in that order. Configure Git's credential helper to supply the password or token. The profile's `--vault-key` controls storage of API credentials, not credentials used by `git clone`. If not set, the default value is `bitbucket-cli`.

On Linux and macOS, the system keychain will be used to retrieve the credentials. On Windows, the Windows Credential Manager will be used to retrieve the credentials. And the username should be `<vaultkey>:<cloneuser>` or `<vaultkey>:<user>`.

You can create a repository with the `bb repo create` command:

```bash
bb repo create myrepository_slug \
  --name      myrepository \
  --project   myproject \
  --workspace myworkspace
```

If the `--project` flag is not provided, the repository will be created in the default project of the profile.

You can also set the repository's visibility (`--private` or `--public`), `--description`, `--language`, `--main-branch`, and `--fork-policy` (default is `no_public_forks`). These flags are also available with `bb repo update` and `bb repo fork`.

You can update a repository with the `bb repo update` command:

```bash
bb repo update myrepository \
  --private \
  --fork-policy no_public_forks
```

You can delete a repository with the `bb repo delete` command:

```bash
bb repo delete myrepository
```

You can fork a repository with the `bb repo fork` command:

```bash
bb repo fork myrepository \
  --workspace myworkspace \
  --project   myproject \
  --name      myfork
```

You can list the forks of a repository with the `bb repo get --forks` command:

```bash
bb repo get myrepository --forks
```

### Branches

You can list branches with the `bb branch list` command:

```bash
bb branch list
```

#### Branch Restrictions

You can manage branch restrictions with the `bb branch restriction` command. Branch restrictions allow you to enforce rules on who can perform certain actions on specific branches.

**List branch restrictions:**

You can list all branch restrictions in a repository with the `bb branch restriction list` command:

```bash
bb branch restriction list
```

You can filter restrictions by kind with the `--kind` flag:

```bash
bb branch restriction list --kind push
bb branch restriction list --kind delete
```

You can filter restrictions by pattern with the `--pattern` flag. The pattern is an **exact match** (case-sensitive) on the restriction's pattern, so it finds the very rule you would pass to `bb branch restriction update`. It can be repeated or comma-separated:

```bash
bb branch restriction list --kind push --pattern develop
bb branch restriction list --pattern develop,master
bb branch restriction list --pattern develop --pattern master
```

`--pattern dev` does not show the rules on `dev*` or `*`, even though they apply to `dev`. To get every rule that covers a branch, use the `--branch` flag, which is a **glob match**: a restriction is kept if its pattern matches the branch, where `*` matches any sequence of characters, including `/` (so `*` matches every branch, and `release/*` matches `release/1.0`):

```bash
# Every rule that restricts the develop branch (develop, dev*, *, ...)
bb branch restriction list --branch develop

# Who can push to feature/login?
bb branch restriction list --branch feature/login --kind push
```

With `--branch`, the restrictions that use the branching model (`--branch-match-kind branching_model`) have no pattern, only a branch type (`development`, `production`, `feature`, ...). They are evaluated against the repository's effective branching model: `development` and `production` match their branch, the other types match the branches starting with their prefix (e.g. `feature/`). If the branching model cannot be retrieved, these restrictions are left out and a warning lists them.

The filters are combined with AND. If no restriction matches, the command prints a message such as `No restrictions match pattern dev` (on stderr), and `[]` with `--output json` or `--output yaml`.

You can also sort and select specific columns:

```bash
bb branch restriction list --sort pattern --columns id,kind,pattern
```

**Get a specific branch restriction:**

You can get details of a specific restriction with the `bb branch restriction get` command (aliases: `show`, `info`, `display`):

```bash
bb branch restriction get 123456
bb branch restriction show 123456
```

You can display specific columns:

```bash
bb branch restriction get 123456 --columns id,kind,pattern,users,groups
```

**Create a branch restriction:**

You can create a new branch restriction with the `bb branch restriction create` command (aliases: `add`, `new`):

```bash
# Create a restriction that prevents pushing to the master branch (glob pattern)
bb branch restriction create --kind push --pattern master

# Create a restriction using branching model (requires branch type)
bb branch restriction create --kind push --branch-match-kind branching_model --branch-type production

# Create a restriction and add users
bb branch restriction create --kind push --pattern "release*" --users user1,user2 --groups administrators
```

Supported restriction kinds include:

- `push` - Prevent pushes to the branch
- `delete` - Prevent branch deletion
- `force` - Prevent force pushes
- `restrict_merges` - Restrict who can merge pull requests
- `require_approvals_to_merge` - Require PR approvals
- `require_all_comments_resolved` - Require all comments to be resolved
- `require_no_changes_requested` - Require no "changes requested" in reviews
- `require_default_reviewer_approvals_to_merge` - Require default reviewer approvals
- `enforce_merge_checks` - Enforce merge checks (CI/CD, etc.)
- `reset_pullrequest_approvals_on_change` - Reset approvals when code changes
- `smart_reset_pullrequest_approvals` - Smart reset of approvals

**Update a branch restriction:**

You can update users and groups in a branch restriction with the `bb branch restriction update` command (alias: `edit`):

```bash
# Add a user to a restriction
bb branch restriction update 123456 --add-user john.doe

# Remove a user from a restriction
bb branch restriction update 123456 --remove-user jane.smith

# Add multiple users at once
bb branch restriction update 123456 --add-user user1 --add-user user2

# Clear all users and add new ones
bb branch restriction update 123456 --clear-users --add-user admin1 --add-user admin2

# Add a group
bb branch restriction update 123456 --add-group administrators

# Remove a group
bb branch restriction update 123456 --remove-group read-only-users

# Preview changes with dry-run before committing
bb branch restriction update 123456 --remove-user user1 --dry-run
```

Users can be matched by:

- Nickname (e.g., `john.doe`)
- Full name (e.g., `John Doe`)
- UUID/ID

Groups can be matched by:

- Group name (e.g., `Administrators`)
- Group slug (e.g., `admin-group`)

**Delete a branch restriction:**

You can delete one or more branch restrictions with the `bb branch restriction delete` command (aliases: `remove`, `rm`):

```bash
# Delete a single restriction
bb branch restriction delete 123456

# Delete multiple restrictions
bb branch restriction delete 123456 654321

# Delete with confirmation
bb branch restriction delete 123456 --dry-run
```

### Commits

You can list commits with the `bb commit list` command:

```bash
bb commit list
```

You can restrict the list to commits reachable from some branches or commits, and not reachable from others, with the `--include` and `--exclude` flags (they can be repeated or comma-separated):

```bash
bb commit list --include mybranch --exclude master
```

You can get the details of a commit with the `bb commit get` or `bb commit show` command:

```bash
bb commit get 123456
```

While the completion for commit hashes works, it can be a bit slow if there are a lot of commits in the repository. If you know the first few characters of the commit hash, it will be much faster to complete. You also do not need to enter the full commit hash, the first 7 characters are usually enough to identify a commit. But less can be enough if there are not many commits in the repository.

You can get the difference between two commits with the `bb commit diff` command:

```bash
bb commit diff 123456 654321
```

If you provide only one commit, the difference will be between that commit and its parent:

```bash
bb commit diff 123456
```

If you want to get the diffstat of a commit, you can use the `--stat` flag:

```bash
bb commit diff --stat 123456
```

You can get the common ancestor of two commits with the `bb commit ancestor` command:

```bash
bb commit ancestor 123456 654321
```

You can also get the patch between two commits with the `bb commit patch` command:

```bash
bb commit patch 123456 654321
```

### Tags

You can list tags with the `bb tag list` command:

```bash
bb tag list
```

You can get the details of a tag with the `bb tag get` or `bb tag show` command:

```bash
bb tag get v1.0.0
```

You can create a tag with the `bb tag create` command:

```bash
bb tag create \
  --name    v1.0.0 \
  --message "My tag message" \
  --commit  123456
```

By default, the target of the tag is the latest commit on the default branch.

You can delete tags with the `bb tag delete` command:

```bash
bb tag delete v1.0.0
```

### Pull Requests

You can list pull requests with the `bb pullrequest list` command:

```bash
bb pullrequest list
```

You can get the list of pull requests for a given commit hash (it must be the full hash) with the `--commit` flag:

```bash
bb pullrequest list --commit ae86d5323477989fab3bf3879cd1234543565753
```

You can create a pull request with the `bb pullrequest create` command:

```bash
bb pullrequest create \
  --title "My pull request" \
  --source "my-branch" \
  --destination "master"
```

You can add reviewers to the pull request with the `--reviewer` flag:

```bash
bb pullrequest create \
  --title "My pull request" \
  --source "my-branch" \
  --destination "master" \
  --reviewer    username1 --reviewer {userUUID2}
```

If the first reviewer is `default`, the command will try to get the default reviewers from the repository or project settings.

If you do not use `--reviewer`, the default reviewers are added as well. Use the `--no-default-reviewers` flag to create the pull request without any reviewer.

You can also set the description of the pull request with the `--description` flag, create it as a draft with the `--draft` flag, and close the source branch after the merge with the `--close-source-branch` flag.

You can get the details of a pull request with the `bb pullrequest get` or `bb pullrequest show` command:

```bash
bb pullrequest get 1
```

You can also modify a pull request with the `bb pullrequest update` command:

```bash
bb pullrequest update 1 \
  --title "My pull request" \
  --description "My pull request description"
```

To add or remove reviewers from a pull request, you can use the `--add-reviewer` and `--remove-reviewer` flags:

```bash
bb pullrequest update 1 \
  --add-reviewer    username1 --add-reviewer {userUUID2} \
  --remove-reviewer username3 --remove-reviewer {userUUID4}
```

You can `approve`or `unapprove` a pull request with the `bb pullrequest approve` or `bb pullrequest unapprove` command:

```bash
bb pullrequest approve 1
```

If no pull request is provided, the command will try to approve the opened pull request with the current branch.

You can `decline` a pull request with the `bb pullrequest decline` command:

```bash
bb pullrequest decline 1
```

If no pull request is provided, the command will try to decline the opened pull request with the current branch.

You can `merge` a pull request with the `bb pullrequest merge` command:

```bash
bb pullrequest merge 1
```

If no pull request is provided, the command will try to merge the opened pull request with the current branch.

You can choose the merge strategy with the `--merge-strategy` flag (`merge_commit` (default), `squash`, or `fast_forward`), set the merge commit message with the `--message` flag, and close the source branch with the `--close-source-branch` flag:

```bash
bb pullrequest merge 1 --merge-strategy squash --message "My merge" --close-source-branch
```

You can also merge the pull request asynchronously with the `--async` flag:

```bash
bb pullrequest merge 1 --async
```

In that case, you will receive a merge task ID in return, and you can check the status of the merge task with the `bb pullrequest merge-status` command:

```bash
bb pullrequest merge-status 1 --task-id 6a0ddb61-40cf-4224-b9e8-bbb5852c66ba
```

If no pull request is provided, the command will try to request the merge status of the opened pull request with the current branch.

You can request changes on a pull request with the `bb pullrequest request-changes` command:

```bash
bb pullrequest request-changes 1
```

If no pull request is provided, the command will try to request changes on the opened pull request with the current branch.

To remove the request for changes, you can use the `bb pullrequest remove-request-changes` command:

```bash
bb pullrequest remove-request-changes 1
```

If no pull request is provided, the command will try to remove the request for changes on the opened pull request with the current branch.

You can see the activities of a pull request with the `bb pullrequest activities` command:

```bash
bb pullrequest activities 1
```

If no pull request is provided, the command will try to list the activities of the opened pull request with the current branch.

You can list the commits of a pull request with the `bb pullrequest commits` command:

```bash
bb pullrequest commits 1
```

If no pull request is provided, the command will try to list the commits of the opened pull request with the current branch.

You can see the diff of a pull request with the `bb pullrequest diff` command:

```bash
bb pullrequest diff 1
```

If no pull request is provided, the command will try to show the diff of the opened pull request with the current branch.

You can get the diffstat of a pull request with the `bb pullrequest diff --stat` command:

```bash
bb pullrequest diff --stat 1
```

If no pull request is provided, the command will try to show the diffstat of the opened pull request with the current branch.

You can also get the patch of a pull request with the `bb pullrequest patch` command:

```bash
bb pullrequest patch 1
```

If no pull request is provided, the command will try to show the patch of the opened pull request with the current branch.

#### Pull Request Comments

You can list the comments of a pull request with the `bb pullrequest comment list` command:

```bash
bb pullrequest comment list --pullrequest 1
```

You can add a comment to a pull request with the `bb pullrequest comment create` or `bb pullrequest comment add` command:

```bash
bb pullrequest comment add --pullrequest 1 \
  --comment "My comment" \
  --file    README.md \
  --line    404
```

You can comment on a range of lines with the `--from` and `--to` flags (instead of `--line`), reply to an existing comment with the `--parent` flag, and mark the comment as pending (i.e. part of a review not yet published) with the `--pending` flag:

```bash
bb pullrequest comment add --pullrequest 1 \
  --comment "My reply" \
  --parent  452466
```

You can resolve a comment with the `bb pullrequest comment resolve` command:

```bash
bb pullrequest comment resolve --pullrequest 1 452466
```

You can re-open a comment with the `bb pullrequest comment reopen` command:

```bash
bb pullrequest comment reopen --pullrequest 1 452466
```

You can get the details of a comment with the `bb pullrequest comment get` or `bb pullrequest comment show` command:

```bash
bb pullrequest comment get --pullrequest 1 452466
```

You can update a comment with the `bb pullrequest comment update` command:

```bash
bb pullrequest comment update --pullrequest 1 452466 \
  --comment "My comment"
```

You can delete a comment with the `bb pullrequest comment delete` command:

```bash
bb pullrequest comment delete --pullrequest 1 452466
```

#### Pull Request Tasks

You can list the tasks of a pull request with the `bb pullrequest task list` command:

```bash
bb pullrequest task list --pullrequest 1
```

You can add a task to a pull request with the `bb pullrequest task create` or `bb pullrequest task add` command:

```bash
bb pullrequest task create --pullrequest 1 \
  --content "My task"
```

You can reference a comment in a task with the `--comment` flag:

```bash
bb pullrequest task create --pullrequest 1 \
  --content "My task" \
  --comment 452466
```

You can also mark the task as pending with the `--pending` flag.

You can get the details of a task with the `bb pullrequest task get` or `bb pullrequest task show` command:

```bash
bb pullrequest task get --pullrequest 1 7643545
```

You can complete a task with the `bb pullrequest task update` command:

```bash
bb pullrequest task update --pullrequest 1 7643545 \
  --state RESOLVED
```

You can also re-open a task with the same command:

```bash
bb pullrequest task update --pullrequest 1 7643545 \
  --state UNRESOLVED
```

The same command can change the content of the task with the `--content` flag.

You can delete a task with the `bb pullrequest task delete` command:

```bash
bb pullrequest task delete --pullrequest 1 7643545
```

### Issues

You can list issues with the `bb issue list` command:

```bash
bb issue list
```

By default, all open and new issues are listed. You can use the `--state` flag to filter the issues by state:

```bash
bb issue list --state open
```

The flag `--state` can be used multiple times to filter by multiple states:

```bash
bb issue list --state open --state new --state resolved,wontfix
```

You can create an issue with the `bb issue create` command:

```bash
bb issue create \
  --title       "My issue" \
  --description "My issue description" \
  --kind        bug  \
  --priority    major
```

You must also set the kind of the issue with the `--kind` flag (`bug` (default), `enhancement`, `proposal`, or `task`), its priority with the `--priority` flag (`trivial`, `minor`, `major` (default), `critical`, or `blocker`), and, optionally, its assignee with the `--assignee` flag (`myself` or a user ID).

You can get the details of an issue with the `bb issue get` or `bb issue show` command:

```bash
bb issue get 1
```

You can see the history of changes of an issue with the `--changes` flag:

```bash
bb issue get 1 --changes
```

You can update an issue with the `bb issue update` command:

```bash
bb issue update 1 \
  --title       "My issue" \
  --description "My issue description"
```

The `--kind`, `--priority`, and `--assignee` flags are also available, as well as the `--version` flag to set the version (by name) the issue belongs to.

You can delete an issue with the `bb issue delete` command:

```bash
bb issue delete 1
```

You can vote for an issue with the `bb issue vote` command:

```bash
bb issue vote 1
```

You can unvote for an issue with the `bb issue unvote` command:

```bash
bb issue unvote 1
```

You can watch an issue with the `bb issue watch` command:

```bash
bb issue watch 1
```

You can check if you are watching an issue with the `--check` flag:

```bash
bb issue watch 1 --check
```

You can unwatch an issue with the `bb issue unwatch` command:

```bash
bb issue unwatch 1
```

You can list the comments of an issue with the `bb issue comment list` command:

```bash
bb issue comment list --issue 1
```

You can add a comment to an issue with the `bb issue comment create` or `bb issue comment add` command:

```bash
bb issue comment add --issue 1 \
  --comment "My comment"
```

You can get the details of a comment with the `bb issue comment get` or `bb issue comment show` command:

```bash
bb issue comment get --issue 1 7643545
```

You can update a comment with the `bb issue comment update` command:

```bash
bb issue comment update --issue 1 7643545 \
  --comment "My comment"
```

You can delete a comment with the `bb issue comment delete` command:

```bash
bb issue comment delete --issue 1 7643545
```

You can list the attachments of an issue with the `bb issue attachment list` command:

```bash
bb issue attachment list --issue 1
```

You can upload an attachment to an issue with the `bb issue attachment upload` command:

```bash
bb issue attachment upload --issue 1 myattachment.zip
```

You can download an attachment with the `bb issue attachment download` command:

```bash
bb issue attachment download --issue 1 myattachment.zip
```

You can delete an attachment with the `bb issue attachment delete` command:

```bash
bb issue attachment delete --issue 1 myattachment.zip
```

### Components

You can list the issue tracker components of a repository with the `bb component list` command:

```bash
bb component list
```

You can get the details of a component with the `bb component get` or `bb component show` command:

```bash
bb component get 123456
```

### Artifacts (Downloads)

You can list artifacts with the `bb artifact list` command:

```bash
bb artifact list
```

By default the current repository is used, you can specify a repository with the `--repository` flag.

You can also upload an artifact with the `bb artifact upload` command:

```bash
bb artifact upload myartifact.zip
```

At the moment, only one file at a time is supported (no folders or stdin). The artifact name is the file name.

You can download an artifact with the `bb artifact download` command:

```bash
bb artifact download myartifact.zip
```

You can provide a `--destination` flag to specify the destination folder. If the folder does not exist, it will be created.

You can also pass the `--progress` flag to display a progress bar when upload/downloading artifacts. This override the default value set at the Profile level.

Finally, you can delete an artifact with the `bb artifact delete` command:

```bash
bb artifact delete myartifact.zip
```

### Pipelines

You can list pipelines with the `bb pipeline list` command:

```bash
bb pipeline list
```

By default the current repository is used, you can specify a repository with the `--repository` flag.

If there are too many pipelines and `bb pipeline list` seems to hang, you can use the `--limit` flag to set the maximum number of pipelines to retrieve. By default, the limit is set to 0, which means no limit.

You can get the details of a pipeline with the `bb pipeline get` or `bb pipeline show` command:

```bash
bb pipeline get 123456
```

You can start a pipeline with the `bb pipeline trigger` command:

```bash
bb pipeline trigger --branch master --variable KEY1=VALUE1 --variable KEY2=VALUE2
```

By default, the pipeline is started on the current branch. You can also specify a tag or a commit with the `--tag` or `--commit` flags instead of a branch.

You can also use the `--pattern` flag to specify the pipeline definition to use when triggering the pipeline.

You can stop a running pipeline with the `bb pipeline stop` command:

```bash
bb pipeline stop 123456
```

You can get the list of the steps of a pipeline with the `bb pipeline step list` command:

```bash
bb pipeline step list --pipeline 123456
```

With the `--show-logs-command` flag, the command to get the logs of each step is also displayed (this flag is also available with `bb pipeline step get`).

You can get the details of a step with the `bb pipeline step get` or `bb pipeline step show` command:

```bash
bb pipeline step get --pipeline 123456 {stepUUID}
```

You can get the logs of a step with the `bb pipeline step logs` command:

```bash
bb pipeline step logs --pipeline 123456 {stepUUID}
```

You can display the report of a step with the `bb pipeline step report` command:

```bash
bb pipeline step report --pipeline 123456 {stepUUID}
```

You can list the test cases of a step with the `bb pipeline step cases` command:

```bash
bb pipeline step cases --pipeline 123456 {stepUUID}
```

Steps must be given by their UUID, which you can find with `bb pipeline step list --pipeline <pipeline-id>`.

### GPG Keys

You can list GPG keys with the `bb gpg-key list` (or `bb key list`) command:

```bash
bb gpg-key list
```

By default, the keys are listed for the current user. You can specify a user with the `--user` flag.

You can also get the details of a GPG key with the `bb gpg-key get` or `bb gpg-key show` command:

```bash
bb gpg-key get <fingerprint>
```

By default, the key is retrieved for the current user. You can specify a user with the `--user` flag.

You can create a GPG key with the `bb gpg-key create` command:

```bash
bb gpg-key create \
  --user <user-id> \
  --name <keyname> \
  --key <key>
```

The key name is optional. You can also provide the key in a file with the `--key-file` flag. If the filename is `-`, the key is read from stdin.

If the `--user` flag is not provided, the key is created for the user associated with the current profile. If it is provided, it must be the UUID of the user, not the username.

You can delete one or more GPG keys with the `bb gpg-key delete` command:

```bash
bb gpg-key delete <fingerprint>
```

### SSH Keys

You can list SSH keys with the `bb ssh-key list` command:

```bash
bb ssh-key list
```

By default, the keys are listed for the current user. You can specify a user with the `--user` flag.

You can also get the details of an SSH key with the `bb ssh-key get` or `bb ssh-key show` command:

```bash
bb ssh-key get <fingerprint>
```

By default, the key is retrieved for the current user. You can specify a user with the `--user` flag.

You can create an SSH key with the `bb ssh-key create` command:

```bash
bb ssh-key create \
  --user <user-id> \
  --name <keyname> \
  --key <key>
```

The key name is optional. You can also provide the key in a file with the `--key-file` flag. If the filename is `-`, the key is read from stdin. You can set an expiration date for the key with the `--expires-on` flag (RFC3339 format, e.g. `2027-01-01T00:00:00Z`).

If the `--user` flag is not provided, the key is created for the user associated with the current profile. If it is provided, it must be the UUID of the user, not the username.

You can delete one or more SSH keys with the `bb ssh-key delete` command:

```bash
bb ssh-key delete <fingerprint>
```

### Cache

The bitbucket-cli caches some data to speed up the commands. The following items are cached:

- workspaces
- repositories
- users

The cache is stored in the [os.UserCacheDir](https://pkg.go.dev/os#UserCacheDir) directory, under `bitbucket`. The values are stored for a duration of 5 minutes, you can override this value with the environment variable `BITBUCKET_CLI_CACHE_DURATION` (for the format please follow [core.ParseDuration](https://pkg.go.dev/github.com/gildas/go-core#ParseDuration)). By default, the items are stored as JSON files unencrypted. To encrypt these files, you can set the environment variable `BITBUCKET_CLI_CACHE_ENCRYPTIONKEY` with an AES-256 key. The key must follow the [crypto/aes](https://pkg.go.dev/crypto/aes) requirements.

You can clear the cache with the `bb cache clear` command:

```bash
bb cache clear
```

### Completion

`bb` supports completion for Bash, fish, Powershell, and zsh.

**Note:** Some completions, like the user nicknames of `bb group member add` and `bb group member remove`, match what you typed without regard to case: `bb group member add developers al<TAB>` proposes both `Alice` and `alfred`. The shell filters the proposed values again before showing them, and some shells do that case-sensitively by default:

- Bash filters case-sensitively, unless readline is told otherwise. Add this line to your `~/.inputrc`:

  ```text
  set completion-ignore-case on
  ```

- zsh follows your completion matchers. Add this line to your `~/.zshrc` (most frameworks, like Oh My Zsh, already set it):

  ```bash
  zstyle ':completion:*' matcher-list 'm:{a-z}={A-Z}'
  ```

- fish and Powershell ignore case already, there is nothing to set up.

#### Bash

To enable completion, run the following command:

```bash
source <(bb completion bash)
```

You can also add this line to your `~/.bashrc` file to enable completion for every new shell, or save the completion script in your bash-completion folder:

```bash
bb completion bash > ~/.local/share/bash-completion/completions/bb
```

#### fish

To enable completion, run the following command:

```bash
bb completion fish | source
```

You can also add this line to your `~/.config/fish/config.fish` file to enable completion for every new shell, or save the completion script in your fish completions folder:

```bash
bb completion fish > ~/.config/fish/completions/bb.fish
```

#### Powershell

To enable completion, run the following command:

```pwsh
bb completion powershell | Out-String | Invoke-Expression
```

You can also add the output of the above command to your `$PROFILE` file to enable completion for every new shell.

#### zsh

To enable completion, run the following command:

```bash
source <(bb completion zsh)
```

You can also save the completion script in your functions folder to enable completion for every new shell.

```bash
bb completion zsh > "${fpath[1]}/_bb"
```

On macOS, you can add the completion to the brew functions:

```bash
bb completion zsh > "$(brew --prefix)/share/zsh/site-functions/_bb"
```

### Obtaining logs for debugging

If you encounter an issue with `bb`, you can obtain logs to help with debugging.

You can instruct `bb` to log its activity by using the `--log` flag:

```bash
bb --log tmp/bb.log workspace list
```

or with the environment variable `LOG_DESTINATION`:

```bash
LOG_DESTINATION=tmp/bb.log bb workspace list
```

`bb` will create the log file as needed (but it will not create the parent directories). By default, the log level is set to `info`, but you can set it to `debug` to get more detailed logs:

```bash
LOG_LEVEL=DEBUG bb --log tmp/bb.log workspace list
```

Or, with the `--debug` flag:

```bash
bb --log tmp/bb.log --debug workspace list
```

`bb` does not load `.env` files: a `.env` in an untrusted folder could otherwise redirect your credentials (through a proxy, for example) or log them.

If you set the log level to DEBUG or more, `bb` will also log the source of the log message (file and line number, function name).

`bb` will write log messages following the format in [gildas/go-logger](https://github.com/gildas/go-logger). You can find some extra information about the log configuration in the documentation of that package. You can use [gildas/lv](https://github.com/gildas/lv) or [The Bunyan log viewer](https://github.com/trentm/node-bunyan) to view the logs in a human readable format.

**Notes**:

- `bb` tries hard to not log sensitive information, but be careful when sharing the logs, and make sure to remove any sensitive information before sharing them. You can open an [issue](https://github.com/gildas/bitbucket-cli/issues) if you feel like `bb` is logging sensitive information it should not. (We will do our best to fix it as soon as possible)
- If you set the log level to `TRACE`, the logs will contain the full HTTP requests and responses, including headers and body, except for the credentials and the OAuth 2.0 token exchanges. This can be useful for debugging, but it can also contain sensitive information, so be careful when sharing these logs.
- When sending the logs to our team, please send the JSON version, not the pretty printed version, as it will be easier to analyze.

## TODO

We will add more commands in the future. If you have any suggestions, please open an issue.

We are in the process of adding support for Bitbucket Server/Data Center. (Issue [#65](https://github.com/gildas/bitbucket-cli/issues/65), Branch [feature/Issue-#65-Datacenter](https://github.com/gildas/bitbucket-cli/tree/feature/Issue-%2365-Datacenter))

## Stargazers over time

[![Stargazers over time](https://starchart.cc/gildas/bitbucket-cli.svg?variant=adaptive)](https://starchart.cc/gildas/bitbucket-cli)
