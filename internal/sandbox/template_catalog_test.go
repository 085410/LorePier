package sandbox

import "testing"

func TestIsStandardTemplateRecognizesProviderScopedName(t *testing.T) {
	for _, name := range []string{"lorepier", "team/lorepier", "project-b89e/LorePier"} {
		if !isStandardTemplate(name) {
			t.Fatalf("expected %q to identify the LorePier standard template", name)
		}
	}
	if isStandardTemplate("lorepier-custom") {
		t.Fatal("custom template must not be treated as the standard template")
	}
	if isStandardTemplate(DesktopTemplateName) {
		t.Fatal("the desktop sibling must not be classified as the CLI standard template")
	}
}

func TestIsDesktopTemplateRecognizesProviderScopedName(t *testing.T) {
	for _, name := range []string{"lorepier-desktop", "team/lorepier-desktop", "project-b89e/LorePier-Desktop"} {
		if !isDesktopTemplate(name) {
			t.Fatalf("expected %q to identify the LorePier desktop template", name)
		}
	}
	if isDesktopTemplate("lorepier") {
		t.Fatal("the CLI template must not be classified as desktop")
	}
	if isDesktopTemplate("lorepier-desktop-custom") {
		t.Fatal("a similarly prefixed custom name must not be the desktop template")
	}
}

func TestClassifyLorePierTemplatePrefersNameOverImage(t *testing.T) {
	standard, desktop := classifyLorePierTemplate(DesktopTemplateName, DefaultDockerImage)
	if standard || !desktop {
		t.Fatalf(
			"named desktop template must be desktop even if the image repo matches CLI, got standard=%v desktop=%v",
			standard, desktop,
		)
	}
	standard, desktop = classifyLorePierTemplate(StandardTemplateName, DefaultDesktopDockerImage)
	if !standard || desktop {
		t.Fatalf(
			"named CLI template must stay CLI even if the image tag is desktop, got standard=%v desktop=%v",
			standard, desktop,
		)
	}
}

func TestClassifyLorePierTemplateNamelessImageUsesTag(t *testing.T) {
	standard, desktop := classifyLorePierTemplate("", DefaultDockerImage)
	if !standard || desktop {
		t.Fatalf("CLI image with no name must be standard, got standard=%v desktop=%v", standard, desktop)
	}
	standard, desktop = classifyLorePierTemplate("", DefaultDesktopDockerImage)
	if standard || !desktop {
		t.Fatalf("desktop image with no name must be desktop, got standard=%v desktop=%v", standard, desktop)
	}
	standard, desktop = classifyLorePierTemplate("", DefaultCubeDesktopTemplateImage)
	if standard || !desktop {
		t.Fatalf("Cube desktop image with no name must be desktop, got standard=%v desktop=%v", standard, desktop)
	}
}
