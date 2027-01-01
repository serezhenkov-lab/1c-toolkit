"""Guard background refresh behavior even when the Windows client stand isn't installed."""
from pathlib import Path
import unittest
from xml.etree import ElementTree


FORMS = Path(__file__).resolve().parents[1] / "1c/MCPToolkit/MCPToolkit/Forms"


class EditorTests(unittest.TestCase):
    def test_refresh_only_on_value_change(self):
        for name in ("Форма", "ФормаУправленияСервером"):
            root = ElementTree.parse(FORMS / name / "Ext/Form.xml")
            fields = root.findall(".//{*}InputField")
            self.assertTrue(fields)
            for field in fields:
                if field.findtext("{*}ReadOnly") == "true":
                    continue
                with self.subTest(form=name, editor=field.get("name")):
                    self.assertEqual(field.findtext("{*}EditTextUpdate"), "OnValueChange")

    def test_storage_comparison_available_on_server(self):
        module = (FORMS / "Форма/Ext/Form/Module.bsl").read_text(encoding="utf-8-sig")
        write = module.split("Функция ЗаписатьНастройкуМаршрута(", 1)[1].split("КонецФункции", 1)[0]
        self.assertNotIn("LifecycleТочноРавны(", write)
