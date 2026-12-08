package cmd

import (
	"bytes"
	"fmt"
	cobbler "github.com/cobbler/cobblerclient"
	"github.com/spf13/cobra"
	"io"
	"strings"
	"testing"
)

func createImage(client cobbler.Client, name string) (*cobbler.Image, error) {
	image := cobbler.NewImage()
	image.Name = name
	return client.CreateImage(image)
}

func removeImage(client cobbler.Client, name string) error {
	handle, err := client.GetImageHandle(name)
	if err != nil {
		return err
	}
	return client.DeleteImage(handle)
}

func Test_ImageAddCmd(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "plain",
			args: args{
				command: []string{"--config", "../testing/.cobbler.yaml", "image", "add", "--name", "test-plain"},
			},
			want:    "Image test-plain created",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Cleanup
			var err error
			defer func() {
				// Client is initialized since this is the cleanup
				cleanupErr := removeImage(Client, tt.args.command[5])
				cobbler.FailOnError(t, cleanupErr)
			}()
			// Arrange
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err = rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			stdoutBytes, err := io.ReadAll(stdout)
			if err != nil {
				t.Fatal(err)
			}
			stdoutString := string(stdoutBytes)
			if !strings.Contains(stdoutString, tt.want) {
				fmt.Println(stdoutString)
				t.Fatal("Item creation message missing")
			}
		})
	}
}

func Test_ImageCopyCmd(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "plain",
			args: args{
				command: []string{
					"--config",
					"../testing/.cobbler.yaml",
					"image",
					"copy",
					"--name",
					"image-to-copy",
					"--newname",
					"copied-image",
				},
			},
			want:    "Event ID:",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Cleanup
			var err error
			defer func() {
				// Client is initialized since this is the cleanup
				cleanupErr := removeImage(Client, tt.args.command[5])
				cobbler.FailOnError(t, cleanupErr)
				cleanupErr = removeImage(Client, tt.args.command[7])
				cobbler.FailOnError(t, cleanupErr)
			}()
			// Arrange
			setupClient(t)
			_, err = createImage(Client, tt.args.command[5])
			cobbler.FailOnError(t, err)
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err = rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			FailOnNonEmptyStream(t, stdout)
			copiedHandle, err := Client.GetImageHandle(tt.args.command[7])
			cobbler.FailOnError(t, err)
			_, err = Client.GetImage(copiedHandle, false, false)
			cobbler.FailOnError(t, err)
		})
	}
}

func Test_ImageEditCmd(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "plain",
			args: args{
				command: []string{
					"--config",
					"../testing/.cobbler.yaml",
					"image",
					"edit",
					"--name",
					"test-image-edit",
					"--comment",
					"testcomment",
				},
			},
			want:    "Event ID:",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Cleanup
			var err error
			defer func() {
				// Client is initialized since this is the cleanup
				cleanupErr := removeImage(Client, tt.args.command[5])
				cobbler.FailOnError(t, cleanupErr)
			}()
			// Arrange
			setupClient(t)
			_, err = createImage(Client, tt.args.command[5])
			cobbler.FailOnError(t, err)
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err = rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			FailOnNonEmptyStream(t, stdout)
			editedHandle, err := Client.GetImageHandle(tt.args.command[5])
			cobbler.FailOnError(t, err)
			updatedImage, err := Client.GetImage(editedHandle, false, false)
			cobbler.FailOnError(t, err)
			if updatedImage.Comment != "testcomment" {
				t.Fatal("image update wasn't successful")
			}
		})
	}
}

func Test_ImageEditCmd_VirtUEFI(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "plain",
			args: args{
				command: []string{
					"--config",
					"../testing/.cobbler.yaml",
					"image",
					"edit",
					"--name",
					"test-image-edit-virt-uefi",
					"--virt-uefi=true",
				},
			},
			want:    "Event ID:",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Cleanup
			var err error
			defer func() {
				// Client is initialized since this is the cleanup
				cleanupErr := removeImage(Client, tt.args.command[5])
				cobbler.FailOnError(t, cleanupErr)
			}()
			// Arrange
			setupClient(t)
			_, err = createImage(Client, tt.args.command[5])
			cobbler.FailOnError(t, err)
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err = rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			FailOnNonEmptyStream(t, stdout)
			editedHandle, err := Client.GetImageHandle(tt.args.command[5])
			cobbler.FailOnError(t, err)
			updatedImage, err := Client.GetImage(editedHandle, false, false)
			cobbler.FailOnError(t, err)
			if !updatedImage.Virt.UEFI {
				t.Fatal("image virt-uefi update wasn't successful")
			}
		})
	}
}

// Test_ImageCopyCmd_UID exercises the --uid sibling flag on copy.
func Test_ImageCopyCmd_UID(t *testing.T) {
	name := "test-image-copy-uid"
	newName := "test-image-copied-uid"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	t.Cleanup(func() {
		if err := removeImage(Client, name); err != nil {
			t.Errorf("cleanup: remove image %s: %v", name, err)
		}
	})
	t.Cleanup(func() {
		if err := removeImage(Client, newName); err != nil {
			t.Errorf("cleanup: remove image %s: %v", newName, err)
		}
	})
	uid, err := Client.GetImageHandle(name)
	cobbler.FailOnError(t, err)
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs(
		[]string{"--config", "../testing/.cobbler.yaml", "image", "copy", "--uid", uid, "--newname", newName},
	)
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	FailOnNonEmptyStream(t, stdout)
	copiedHandle, err := Client.GetImageHandle(newName)
	cobbler.FailOnError(t, err)
	_, err = Client.GetImage(copiedHandle, false, false)
	cobbler.FailOnError(t, err)
}

// Test_ImageEditCmd_UID exercises the --uid sibling flag on edit.
func Test_ImageEditCmd_UID(t *testing.T) {
	name := "test-image-edit-uid"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	t.Cleanup(func() {
		if err := removeImage(Client, name); err != nil {
			t.Errorf("cleanup: remove image %s: %v", name, err)
		}
	})
	uid, err := Client.GetImageHandle(name)
	cobbler.FailOnError(t, err)
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs(
		[]string{"--config", "../testing/.cobbler.yaml", "image", "edit", "--uid", uid, "--comment", "testcomment-uid"},
	)
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	FailOnNonEmptyStream(t, stdout)
	updatedImage, err := Client.GetImage(uid, false, false)
	cobbler.FailOnError(t, err)
	if updatedImage.Comment != "testcomment-uid" {
		t.Fatal("image update via --uid wasn't successful")
	}
}

func Test_ImageFindCmd(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "plain",
			args: args{
				command: []string{"--config", "../testing/.cobbler.yaml", "image", "find", "--name", "test-image-find"},
			},
			want:    "Event ID:",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Cleanup
			imageName := "test-image-find"
			var err error
			defer func() {
				// Client is initialized since this is the cleanup
				cleanupErr := removeImage(Client, imageName)
				cobbler.FailOnError(t, cleanupErr)
			}()
			// Arrange
			setupClient(t)
			_, err = createImage(Client, imageName)
			cobbler.FailOnError(t, err)
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err = rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			stdoutBytes, err := io.ReadAll(stdout)
			if err != nil {
				t.Fatal(err)
			}
			stdoutString := string(stdoutBytes)
			if !strings.Contains(stdoutString, imageName) {
				fmt.Println(stdoutString)
				t.Fatal("finding the image was unsuccessful")
			}
		})
	}
}

func Test_ImageListCmd(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name:    "plain",
			args:    args{command: []string{"--config", "../testing/.cobbler.yaml", "image", "list"}},
			want:    "images:",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err := rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			stdoutBytes, err := io.ReadAll(stdout)
			if err != nil {
				t.Fatal(err)
			}
			stdoutString := string(stdoutBytes)
			if !strings.Contains(stdoutString, tt.want) {
				fmt.Println(stdoutString)
				t.Fatal("image list marker not located in output")
			}
		})
	}
}

func Test_ImageRemoveCmd(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "plain",
			args: args{
				command: []string{
					"--config",
					"../testing/.cobbler.yaml",
					"image",
					"remove",
					"--name",
					"test-image-remove",
				},
			},
			want:    "Event ID:",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			setupClient(t)
			_, err := createImage(Client, tt.args.command[5])
			cobbler.FailOnError(t, err)
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err = rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			FailOnNonEmptyStream(t, stdout)
			result, err := Client.HasItem("image", tt.args.command[5])
			cobbler.FailOnError(t, err)
			if result {
				// A missing item means we get "false", as such we error when we find an item.
				t.Fatal("image not successfully removed")
			}
		})
	}
}

// Test_ImageRemoveCmd_UID exercises the --uid sibling flag on remove.
func Test_ImageRemoveCmd_UID(t *testing.T) {
	name := "test-image-remove-uid"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	uid, err := Client.GetImageHandle(name)
	cobbler.FailOnError(t, err)
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs([]string{"--config", "../testing/.cobbler.yaml", "image", "remove", "--uid", uid})
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	FailOnNonEmptyStream(t, stdout)
	result, err := Client.HasItem("image", name)
	cobbler.FailOnError(t, err)
	if result {
		t.Fatal("image not successfully removed via --uid")
	}
}

func Test_ImageRenameCmd(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "plain",
			args: args{
				command: []string{
					"--config",
					"../testing/.cobbler.yaml",
					"image",
					"rename",
					"--name",
					"test-image-rename",
					"--newname",
					"test-image-renamed",
				},
			},
			want:    "Event ID:",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Cleanup
			imageName := "test-image-rename"
			newImageName := "test-image-renamed"
			var err error
			defer func() {
				// Client is initialized since this is the cleanup
				cleanupErr := removeImage(Client, newImageName)
				cobbler.FailOnError(t, cleanupErr)
			}()
			// Arrange
			setupClient(t)
			_, err = createImage(Client, imageName)
			cobbler.FailOnError(t, err)
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err = rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			FailOnNonEmptyStream(t, stdout)
			resultOldName, err := Client.HasItem("image", imageName)
			cobbler.FailOnError(t, err)
			if resultOldName {
				t.Fatal("image not successfully renamed (old name present)")
			}
			resultNewName, err := Client.HasItem("image", newImageName)
			cobbler.FailOnError(t, err)
			if !resultNewName {
				t.Fatal("image not successfully renamed (new name not present)")
			}
		})
	}
}

func Test_ImageReportCmd(t *testing.T) {
	type args struct {
		command []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "plain",
			args: args{
				command: []string{
					"--config",
					"../testing/.cobbler.yaml",
					"image",
					"report",
					"--name",
					"test-image-report",
				},
			},
			want:    ": test-image-report",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Cleanup
			imageName := "test-image-report"
			var err error
			defer func() {
				// Client is initialized since this is the cleanup
				cleanupErr := removeImage(Client, imageName)
				cobbler.FailOnError(t, cleanupErr)
			}()
			// Arrange
			setupClient(t)
			_, err = createImage(Client, imageName)
			cobbler.FailOnError(t, err)
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(tt.args.command)
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err = rootCmd.Execute()

			// Assert
			cobbler.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			stdoutBytes, err := io.ReadAll(stdout)
			if err != nil {
				t.Fatal(err)
			}
			stdoutString := string(stdoutBytes)
			if !strings.Contains(stdoutString, tt.want) {
				fmt.Println(stdoutString)
				t.Fatal("No Event ID present")
			}
		})
	}
}

// Test_ImageRenameCmd_UID exercises the --uid sibling flag on rename.
func Test_ImageRenameCmd_UID(t *testing.T) {
	name := "test-image-rename-uid"
	newName := "test-image-renamed-uid"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	uid, err := Client.GetImageHandle(name)
	cobbler.FailOnError(t, err)
	t.Cleanup(func() {
		if err := removeImage(Client, newName); err != nil {
			t.Errorf("cleanup: remove image %s: %v", newName, err)
		}
	})
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs(
		[]string{"--config", "../testing/.cobbler.yaml", "image", "rename", "--uid", uid, "--newname", newName},
	)
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	FailOnNonEmptyStream(t, stdout)
	resultOldName, err := Client.HasItem("image", name)
	cobbler.FailOnError(t, err)
	if resultOldName {
		t.Fatal("image not successfully renamed via --uid (old name present)")
	}
	resultNewName, err := Client.HasItem("image", newName)
	cobbler.FailOnError(t, err)
	if !resultNewName {
		t.Fatal("image not successfully renamed via --uid (new name not present)")
	}
}

// Test_ImageReportCmd_UID exercises the --uid sibling flag on report.
func Test_ImageReportCmd_UID(t *testing.T) {
	name := "test-image-report-uid"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	t.Cleanup(func() {
		if err := removeImage(Client, name); err != nil {
			t.Errorf("cleanup: remove image %s: %v", name, err)
		}
	})
	uid, err := Client.GetImageHandle(name)
	cobbler.FailOnError(t, err)
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs([]string{"--config", "../testing/.cobbler.yaml", "image", "report", "--uid", uid})
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	stdoutBytes, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stdoutBytes), name) {
		fmt.Println(string(stdoutBytes))
		t.Fatal("image name missing from report --uid output")
	}
}

// Test_ImageReportCmd_All exercises the report branch taken when neither
// --name nor --uid is supplied (report every image).
func Test_ImageReportCmd_All(t *testing.T) {
	name := "test-image-report-all"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	t.Cleanup(func() {
		if err := removeImage(Client, name); err != nil {
			t.Errorf("cleanup: remove image %s: %v", name, err)
		}
	})
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs([]string{"--config", "../testing/.cobbler.yaml", "image", "report"})
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	stdoutBytes, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stdoutBytes), name) {
		fmt.Println(string(stdoutBytes))
		t.Fatal("image name missing from report --all output")
	}
}

// Test_ImageExportCmd exercises the export command's json branch with an
// explicit --name.
func Test_ImageExportCmd(t *testing.T) {
	name := "test-image-export"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	t.Cleanup(func() {
		if err := removeImage(Client, name); err != nil {
			t.Errorf("cleanup: remove image %s: %v", name, err)
		}
	})
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs(
		[]string{"--config", "../testing/.cobbler.yaml", "image", "export", "--name", name, "--format", "json"},
	)
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	stdoutBytes, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stdoutBytes), `"name":"`+name+`"`) {
		fmt.Println(string(stdoutBytes))
		t.Fatal("image name missing from json export output")
	}
}

// Test_ImageExportCmd_UID exercises the export command's --uid sibling flag.
func Test_ImageExportCmd_UID(t *testing.T) {
	name := "test-image-export-uid"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	t.Cleanup(func() {
		if err := removeImage(Client, name); err != nil {
			t.Errorf("cleanup: remove image %s: %v", name, err)
		}
	})
	uid, err := Client.GetImageHandle(name)
	cobbler.FailOnError(t, err)
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs(
		[]string{"--config", "../testing/.cobbler.yaml", "image", "export", "--uid", uid, "--format", "json"},
	)
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	stdoutBytes, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stdoutBytes), `"name":"`+name+`"`) {
		fmt.Println(string(stdoutBytes))
		t.Fatal("image name missing from json export --uid output")
	}
}

// Test_ImageExportCmd_All exercises the export branch taken when neither
// --name nor --uid is supplied, using the yaml format.
func Test_ImageExportCmd_All(t *testing.T) {
	name := "test-image-export-all"
	setupClient(t)
	_, err := createImage(Client, name)
	cobbler.FailOnError(t, err)
	t.Cleanup(func() {
		if err := removeImage(Client, name); err != nil {
			t.Errorf("cleanup: remove image %s: %v", name, err)
		}
	})
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs([]string{"--config", "../testing/.cobbler.yaml", "image", "export", "--format", "yaml"})
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	err = rootCmd.Execute()

	cobbler.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	stdoutBytes, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stdoutBytes), "name: "+name) {
		fmt.Println(string(stdoutBytes))
		t.Fatal("image name missing from yaml export --all output")
	}
}

// Test_UpdateImageFromFlags_JSONFlags is the image counterpart of
// Test_UpdateDistroFromFlags_JSONFlags; see that test's comment for intent and precedence rules.
func Test_UpdateImageFromFlags_JSONFlags(t *testing.T) {
	t.Run("kernel-options-json", func(t *testing.T) {
		cmd := NewImageEditCmd()
		cobbler.FailOnError(t, cmd.Flags().Set("kernel-options", "foo=bar"))
		cobbler.FailOnError(t, cmd.Flags().Set("kernel-options-json", `{"foo": "overridden", "nested": [1, 2]}`))

		image := cobbler.NewImage()
		cobbler.FailOnError(t, updateImageFromFlags(cmd, &image))

		if image.KernelOptions.IsInherited {
			t.Fatal("image.KernelOptions should not be marked inherited")
		}
		if got := image.KernelOptions.Data["foo"]; got != "overridden" {
			t.Errorf("expected --kernel-options-json to override the flat \"foo\" value, got %v", got)
		}
		nested, ok := image.KernelOptions.Data["nested"].([]interface{})
		if !ok || len(nested) != 2 {
			t.Errorf(
				"expected \"nested\" to carry a decoded 2-element list, got %v",
				image.KernelOptions.Data["nested"],
			)
		}
	})

	t.Run("kernel-options-post-json", func(t *testing.T) {
		cmd := NewImageEditCmd()
		cobbler.FailOnError(t, cmd.Flags().Set("kernel-options-post", "foo=bar"))
		cobbler.FailOnError(t, cmd.Flags().Set("kernel-options-post-json", `{"foo": "overridden", "nested": [1, 2]}`))

		image := cobbler.NewImage()
		cobbler.FailOnError(t, updateImageFromFlags(cmd, &image))

		if image.KernelOptionsPost.IsInherited {
			t.Fatal("image.KernelOptionsPost should not be marked inherited")
		}
		if got := image.KernelOptionsPost.Data["foo"]; got != "overridden" {
			t.Errorf("expected --kernel-options-post-json to override the flat \"foo\" value, got %v", got)
		}
		nested, ok := image.KernelOptionsPost.Data["nested"].([]interface{})
		if !ok || len(nested) != 2 {
			t.Errorf(
				"expected \"nested\" to carry a decoded 2-element list, got %v",
				image.KernelOptionsPost.Data["nested"],
			)
		}
	})

	t.Run("template-files-json", func(t *testing.T) {
		cmd := NewImageEditCmd()
		cobbler.FailOnError(t, cmd.Flags().Set("template-files", "motd=snippets/motd"))
		cobbler.FailOnError(
			t,
			cmd.Flags().Set("template-files-json", `{"motd": "snippets/motd-v2", "banner": "snippets/banner"}`),
		)

		image := cobbler.NewImage()
		cobbler.FailOnError(t, updateImageFromFlags(cmd, &image))

		if got := image.TemplateFiles["motd"]; got != "snippets/motd-v2" {
			t.Errorf("expected --template-files-json to override the flat \"motd\" value, got %q", got)
		}
		if got := image.TemplateFiles["banner"]; got != "snippets/banner" {
			t.Errorf("expected --template-files-json to add \"banner\", got %q", got)
		}
	})
}

// Test_UpdateImageFromFlags_VirtRam is the image counterpart of
// Test_UpdateProfileFromFlags_VirtRam / Test_UpdateSystemFromFlags_VirtRam:
// it exercises the plain (non-inherit) "virt-ram" path directly against
// updateImageFromFlags, with no live cobbler server required.
func Test_UpdateImageFromFlags_VirtRam(t *testing.T) {
	cmd := NewImageEditCmd()
	cobbler.FailOnError(t, cmd.Flags().Set("virt-ram", "2048"))

	image := cobbler.NewImage()
	cobbler.FailOnError(t, updateImageFromFlags(cmd, &image))

	if image.Virt.Ram.IsInherited {
		t.Fatal("image.Virt.Ram should not be marked inherited after --virt-ram=2048")
	}
	if image.Virt.Ram.Data != 2048 {
		t.Fatalf("image.Virt.Ram.Data should be 2048 after --virt-ram=2048, got %d", image.Virt.Ram.Data)
	}
}

// Test_UpdateImageFromFlags_VirtFileSize is the --virt-file-size counterpart
// of Test_UpdateImageFromFlags_VirtRam.
func Test_UpdateImageFromFlags_VirtFileSize(t *testing.T) {
	cmd := NewImageEditCmd()
	cobbler.FailOnError(t, cmd.Flags().Set("virt-file-size", "10"))

	image := cobbler.NewImage()
	cobbler.FailOnError(t, updateImageFromFlags(cmd, &image))

	if image.Virt.FileSize.IsInherited {
		t.Fatal("image.Virt.FileSize should not be marked inherited after --virt-file-size=10")
	}
	if image.Virt.FileSize.Data != 10 {
		t.Fatalf("image.Virt.FileSize.Data should be 10 after --virt-file-size=10, got %f", image.Virt.FileSize.Data)
	}
}

// Test_UpdateImageFromFlags_VirtRamInherit is a regression test for G-07:
// "virt-ram-inherit" was never registered as a flag on "image edit" (missing
// IsInheritable: true in imageIntFlagMetadata), and the switch-case handling
// it was copy-pasted from "owners-inherit" and never updated to look up its
// own flag name. Both defects must be fixed for --virt-ram-inherit to work.
func Test_UpdateImageFromFlags_VirtRamInherit(t *testing.T) {
	cmd := NewImageEditCmd()
	cobbler.FailOnError(t, cmd.Flags().Set("virt-ram-inherit", "true"))

	image := cobbler.NewImage()
	cobbler.FailOnError(t, updateImageFromFlags(cmd, &image))

	if !image.Virt.Ram.IsInherited {
		t.Fatal("image.Virt.Ram should be marked inherited after --virt-ram-inherit")
	}
}

// Test_UpdateImageFromFlags_VirtFileSizeInherit is the --virt-file-size-inherit
// counterpart of Test_UpdateImageFromFlags_VirtRamInherit; see that test's
// comment for the G-07 bug shape being guarded against.
func Test_UpdateImageFromFlags_VirtFileSizeInherit(t *testing.T) {
	cmd := NewImageEditCmd()
	cobbler.FailOnError(t, cmd.Flags().Set("virt-file-size-inherit", "true"))

	image := cobbler.NewImage()
	cobbler.FailOnError(t, updateImageFromFlags(cmd, &image))

	if !image.Virt.FileSize.IsInherited {
		t.Fatal("image.Virt.FileSize should be marked inherited after --virt-file-size-inherit")
	}
}
