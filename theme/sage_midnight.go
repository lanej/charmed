package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Charmed maps supplied colors to widget semantics and supplies the emphasis defaults.
func darkPalette(p PaletteConfig) Theme {
	http, syntax := httpColors(Dark, p)

	return Theme{
		Mode:         Dark,
		Background:   p.role(roleSurface),
		Surface:      p.role(roleSurfaceRaised),
		Foreground:   p.role(roleText),
		Muted:        p.role(roleTextMuted),
		GuideColor:   p.role(roleAnnotationGuide),
		Border:       p.role(roleBorder),
		passiveFrame: passiveFrameColors{base: p.role(roleBorder), ink: p.role(roleBorderPassive)},
		Accent:       p.role(roleAccent),
		HeadingColor: p.override(roleHeading, roleAccent),
		KeyHintColor: p.override(roleKeyhint, roleHeading),
		ConfigOn:     p.override(stateConfigurationOn, roleHeading),
		ConfigOff:    p.override(stateConfigurationOff, roleTextMuted),
		Canceled:     p.role(stateExecutionCanceled), DimCanceled: dimColor(p.role(stateExecutionCanceled)),
		UnknownOutcome: p.role(roleTextMuted), DimUnknownOutcome: dimColor(p.role(roleTextMuted)),
		FocusBorder:         p.role(roleFocus),
		FocusBackground:     p.override(roleFocus, roleAccent),
		FocusForeground:     p.override(roleTextInverse, roleSurface),
		SelectionForeground: p.role(roleSelectionFg),
		SelectionBackground: p.role(roleSelectionBg),
		Link:                p.role(roleLink),
		DimLink:             dimColor(p.role(roleLink)),
		Match:               p.role(roleMatch),
		Success:             p.role(roleStatusSuccess),
		Info:                p.role(roleStatusInfo),
		Warning:             p.role(roleStatusWarning),
		Danger:              p.role(roleStatusError),
		Unknown:             p.role(stateHealthUnknown),
		DimUnknown:          dimColor(p.role(stateHealthUnknown)),
		Inactive:            p.role(stateConfigurationOff),
		DimInactive:         p.role(stateConfigurationOff),
		Pending:             p.role(stateExecutionQueued),
		DimPending:          dimColor(p.role(stateExecutionQueued)),
		Running:             p.role(stateExecutionRunning),
		DimRunning:          dimColor(p.role(stateExecutionRunning)),
		Paused:              p.role(stateExecutionPaused),
		DimPaused:           dimColor(p.role(stateExecutionPaused)),
		Connected:           p.role(stateConnectivityConnected),
		DimConnected:        dimColor(p.role(stateConnectivityConnected)),
		Disconnected:        p.override(stateConnectivityDisconnected, stateConfigurationOff),
		DimDisconnected:     p.override(stateConnectivityDisconnected, stateConfigurationOff),
		Disabled:            p.override(stateInteractionDisabled, stateConfigurationOff),
		DimDisabled:         p.override(stateInteractionDisabled, stateConfigurationOff),
		Fresh:               p.role(stateDataFresh),
		DimFresh:            dimColor(p.role(stateDataFresh)),
		Missing:             p.role(stateDataMissing),
		DimMissing:          dimColor(p.role(stateDataMissing)),
		Stale:               p.override(stateDataStale, roleStatusWarning),
		DimForeground:       p.role(roleTextMuted),
		DimSuccess:          dimColor(p.role(roleStatusSuccess)),
		DimInfo:             dimColor(p.role(roleStatusInfo)),
		DimWarning:          dimColor(p.role(roleStatusWarning)),
		DimDanger:           dimColor(p.role(roleStatusError)),
		Trace:               p.role(stateSeverityTrace),
		DimTrace:            p.role(stateSeverityTrace),
		Debug:               p.role(stateSeverityDebug),
		DimDebug:            dimColor(p.role(stateSeverityDebug)),
		Fatal:               p.role(stateSeverityFatal),
		DimFatal:            dimColor(p.role(stateSeverityFatal)),
		FatalBold:           stateSeverityFatalBold,
		Series:              paletteScale(p.Series, "#a798c9", p.swatchValue(swatchBlue), p.swatchValue(swatchDustyRose), p.swatchValue(swatchCopper), p.swatchValue(swatchLichen)),
		Sequential:          paletteScale(p.Sequential, p.roleValue(roleSelectionBg), "#40574a", "#617b69", "#849f8d", p.roleValue(roleAccent)),
		Permissions:         permissionColors(Dark, p),
		HTTP:                http,
		Syntax:              syntax,
		Diff:                diffColors(Dark, p),
		Git:                 darkGitColors(p),
		Tabs:                darkTabs(p),
		Markup: MarkupColors{
			Heading: p.role(roleMarkupHeading), Link: p.role(roleMarkupLink), Strong: p.role(roleMarkupStrong),
			Code: p.role(roleMarkupCode), List: p.role(roleMarkupList), Quote: p.role(roleMarkupQuote),
			LinkDestination: p.role(roleMarkupLinkDestination),
			TableHeader:     p.role(roleMarkupTableHeader),
		},
		Lexical: LexicalColors{
			Function: p.role(roleSyntaxFunction), Type: p.role(roleSyntaxType), Operator: p.role(roleSyntaxOperator),
			Exit:        p.role(roleSyntaxExit),
			BooleanTrue: p.role(roleSyntaxBooleanTrue), BooleanFalse: p.role(roleSyntaxBooleanFalse), Null: p.role(roleSyntaxNull),
			Special: p.role(roleSyntaxSpecial), Variable: p.role(roleSyntaxVariable), Receiver: p.role(roleSyntaxReceiver),
			Constant: p.role(roleSyntaxConstant), VariableReference: p.role(roleSyntaxVariableReference), Section: p.role(roleSyntaxSection),
			Escape: p.role(roleSyntaxEscape), Interpolation: p.role(roleSyntaxInterpolation), Annotation: p.role(roleSyntaxAnnotation),
			Lifetime: p.role(roleSyntaxLifetime), Symbol: p.role(roleSyntaxSymbol),
		},
	}
}

// This reduction preserves 4.5:1 on selected rows for the regular Sage inks.
// States using subtle ink keep the original color at dim emphasis.
func dimColor(ink color.Color) color.Color {
	return lipgloss.Darken(ink, 0.08)
}
