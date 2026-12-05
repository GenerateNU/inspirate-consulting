import { useState } from "react";
import { X } from "lucide-react";
import { cn } from "@/lib/utils";
import { FormField, fieldClass } from "@/profile/components/form-field";
import { SelectField } from "@/profile/components/select-field";

const LABEL = "Campus Setting Preference";

// the kind of place a campus is in; where in the country is the region preference's job
const CAMPUS_SETTINGS = ["City", "Suburbs", "Small town", "Rural"];

// stands in for "Something else" in the select, so it can't clash with a written-in value
const WRITE_IN = "__write_in__";

const OPTIONS = [
  ...CAMPUS_SETTINGS.map((setting) => ({ value: setting, label: setting })),
  { value: WRITE_IN, label: "Something else" },
];

interface CampusSettingFieldProps {
  value: string;
  onChange: (value: string) => void;
}

// a dropdown of common campus settings; picking "Something else" turns it into
// a text box for the student's own words, with a button to go back to the list
export function CampusSettingField({
  value,
  onChange,
}: CampusSettingFieldProps) {
  // what they last switched to; null until they switch, so nothing grabs focus on page load
  const [mode, setMode] = useState<"list" | "write-in" | null>(null);
  // a saved value that isn't one of the options was written in
  const writingIn =
    !CAMPUS_SETTINGS.includes(value) && (value !== "" || mode === "write-in");

  const select = (selected: string) => {
    if (selected === WRITE_IN) {
      setMode("write-in");
      // start the text box empty, not with the option they just left
      if (CAMPUS_SETTINGS.includes(value)) onChange("");
    } else {
      onChange(selected);
    }
  };

  // keep the text box while they type, even if they clear it
  const write = (text: string) => {
    setMode("write-in");
    onChange(text);
  };

  const backToList = () => {
    setMode("list");
    onChange("");
  };

  if (!writingIn) {
    return (
      <SelectField
        label={LABEL}
        value={value}
        onChange={select}
        placeholder="Select setting"
        options={OPTIONS}
        autoFocus={mode === "list"}
      />
    );
  }

  return (
    <FormField label={LABEL}>
      {(id) => (
        <div className="relative">
          <input
            id={id}
            data-slot="profile-input"
            className={cn(fieldClass, "pr-12")}
            placeholder="Describe your ideal campus"
            value={value}
            onChange={(e) => write(e.target.value)}
            maxLength={200}
            autoFocus={mode === "write-in"}
          />
          <button
            type="button"
            data-slot="profile-clear"
            onClick={backToList}
            aria-label="Clear and choose from the list instead"
            title="Choose from the list"
            className="absolute top-1/2 right-3 flex size-8 -translate-y-1/2 items-center justify-center text-charcoal outline-none hover:text-dark-green focus-visible:text-dark-green"
          >
            <X aria-hidden="true" className="size-5" strokeWidth={1.5} />
          </button>
        </div>
      )}
    </FormField>
  );
}
